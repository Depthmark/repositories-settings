package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/metrics"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
	"github.com/depthmark/go-ghkit/webhook"
	"github.com/google/go-github/v76/github"
)

// errWebhookUnconfigured refuses every delivery when no verifier was
// built, so a missing secret fails closed rather than open.
var errWebhookUnconfigured = errors.New("webhook verification is not configured")

type webhookHandler struct {
	deps  Deps
	drift *driftWatch
}

// genericPayload is the union of fields we read from the various event
// shapes. Keeping it flat lets us decode once and dispatch on event +
// action without a per-event struct.
type genericPayload struct {
	Action     string `json:"action"`
	Number     int    `json:"number"`
	Repository struct {
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
		Name          string `json:"name"`
		FullName      string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
	} `json:"repository"`
	PullRequest struct {
		Number int `json:"number"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
		Head struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
			// Repo is the repository the head lives in: a fork's for a
			// pull request from a fork, and null once that fork is deleted.
			Repo *struct {
				FullName string `json:"full_name"`
			} `json:"repo"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
		Merged bool `json:"merged"`
	} `json:"pull_request"`
	Issue struct {
		Number      int `json:"number"`
		PullRequest *struct {
			URL string `json:"url"`
		} `json:"pull_request,omitempty"`
	} `json:"issue"`
	Comment struct {
		Body string `json:"body"`
		User struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"user"`
	} `json:"comment"`
	Ref string `json:"ref"`
	// Sender is whoever caused the event; drift leaves out only
	// repo-settings' own changes.
	Sender struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"sender"`
}

// newWebhookHandler serves /webhook through go-ghkit's webhook.Handler,
// which checks the method, the signature, the size and the Content-Type
// before deliver sees a byte, answers ping itself, and hands every refusal
// to refuse (go/standards/github.md, github/4). Without a verifier every
// delivery is refused.
func newWebhookHandler(d Deps, drift *driftWatch) http.Handler {
	h := &webhookHandler{deps: d, drift: drift}
	if d.WebhookVerifier != nil {
		// NewHandler refuses only a nil argument, and none is nil here;
		// should that change, the fallback below still fails closed.
		if wh, err := webhook.NewHandler(d.WebhookVerifier, h.deliver, h.refuse); err == nil {
			return wh
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.refuse(w, r, http.StatusUnauthorized, errWebhookUnconfigured)
	})
}

// deliver handles a delivery go-ghkit has verified: its signature, its
// size and its Content-Type are checked, and ping never reaches it.
func (h *webhookHandler) deliver(w http.ResponseWriter, r *http.Request, d webhook.Delivery) {
	var p genericPayload
	if err := json.Unmarshal(d.Payload, &p); err != nil {
		h.writeError(w, r.Context(), http.StatusBadRequest, "payload_malformed", err)
		return
	}

	metrics.WebhookEventsTotal.WithLabelValues(d.Event, p.Action).Inc()

	repo := config.Repo{Owner: p.Repository.Owner.Login, Name: p.Repository.Name}
	// A settings change is reported as drift, never applied (task 0026).
	// It comes first because a team event may name no repository, and the
	// drift series counts that too.
	if _, ok := driftResources[d.Event]; ok {
		result := h.drift.observe(d.Event, p.Action, p.Sender.Login, repo)
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "drift": result})
		return
	}
	if repo.Owner == "" || repo.Name == "" {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "no repo"})
		return
	}

	switch d.Event {
	case "push":
		h.handlePush(w, r.Context(), repo, p)
	case "pull_request":
		h.handlePullRequest(w, r.Context(), repo, p)
	case "issue_comment":
		h.handleIssueComment(w, r.Context(), repo, p)
	case "check_run":
		h.handleCheckRun(w, r.Context(), repo, p, d.Payload)
	case "check_suite":
		h.handleCheckSuite(w, r.Context(), repo, p, d.Payload)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "unhandled event"})
	}
}

// handlePush reconciles only when GitHub says the pushed ref is the
// repository's default branch. Missing repository metadata fails safe.
func (h *webhookHandler) handlePush(w http.ResponseWriter, ctx context.Context, repo config.Repo, p genericPayload) {
	defaultBranch := strings.TrimSpace(p.Repository.DefaultBranch)
	if defaultBranch == "" {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "missing default branch"})
		return
	}
	if p.Ref != "refs/heads/"+defaultBranch {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "non-default branch"})
		return
	}
	res, err := h.deps.Settings(ctx, repo, defaultBranch)
	if err != nil {
		h.fail(w, ctx, err)
		return
	}
	rep, err := reconcile(ctx, h.deps, repo, res, config.TriggerPush, false)
	if err != nil {
		h.fail(w, ctx, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// handlePullRequest reviews a pull request into the default branch on
// opened, synchronize and reopened: a dry run, the sticky comment and the
// repo-settings check run. On merged-close it runs a real reconcile.
func (h *webhookHandler) handlePullRequest(w http.ResponseWriter, ctx context.Context, repo config.Repo, p genericPayload) {
	switch p.Action {
	case "opened", "synchronize", "reopened":
		// A pull request into another branch merges nothing the service
		// applies, so it gets no dry run; missing metadata fails safe.
		defaultBranch := strings.TrimSpace(p.Repository.DefaultBranch)
		if defaultBranch == "" {
			writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "missing default branch"})
			return
		}
		if p.PullRequest.Base.Ref != defaultBranch {
			writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "pull request not into the default branch"})
			return
		}
		headRepo := ""
		if p.PullRequest.Head.Repo != nil {
			headRepo = p.PullRequest.Head.Repo.FullName
		}
		h.reviewPullRequest(w, ctx, repo, prTarget{
			Number:      p.PullRequest.Number,
			HeadSHA:     p.PullRequest.Head.SHA,
			IntoDefault: true,
			// An opened pull request has no sticky comment yet.
			MayHaveComment: p.Action != "opened",
			Trust:          &prTrust{Author: p.PullRequest.User.Login, HeadRepo: headRepo, BaseRepo: p.Repository.FullName},
		}, reviewChanges)
	case "closed":
		if !p.PullRequest.Merged {
			writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "pr not merged"})
			return
		}
		res, err := h.deps.Settings(ctx, repo, "")
		if err != nil {
			h.fail(w, ctx, err)
			return
		}
		rep, err := reconcile(ctx, h.deps, repo, res, config.TriggerWebhook, false)
		if err != nil {
			h.fail(w, ctx, err)
			return
		}
		writeJSON(w, http.StatusOK, rep)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "unhandled action"})
	}
}

// handleIssueComment dispatches @-mentions of the bot. Only "created"
// actions on PR-attached issues are interesting; edits and reactions
// would multiply event noise.
func (h *webhookHandler) handleIssueComment(w http.ResponseWriter, ctx context.Context, repo config.Repo, p genericPayload) {
	if p.Action != "created" {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "non-create action"})
		return
	}
	if p.Issue.PullRequest == nil {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "not a PR"})
		return
	}
	// Suppress self-replies: a Bot user posting to its own PR comment
	// could otherwise infinite-loop us.
	if strings.EqualFold(p.Comment.User.Type, "Bot") {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "bot author"})
		return
	}

	cmd := ParseComment(p.Comment.Body, h.deps.AppSlug)
	if cmd.Command == CmdNone {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "no command"})
		return
	}

	switch cmd.Command {
	case CmdHelp:
		_, _ = upsertStickyComment(ctx, h.deps.Client, repo, p.Issue.Number, HelpMarkdown(h.deps.AppSlug, h.deps.Language))
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "command": "help"})
	case CmdRecheck:
		// issue_comment carries no head SHA, and an empty ref loads the
		// default branch, which would replace the PR's plan with main's.
		refs, err := h.deps.Client.PullRequestRefs(ctx, repo, p.Issue.Number)
		if err != nil {
			h.commentError(ctx, repo, p.Issue.Number, catalog.LoadingPullRequestFailed, err)
			h.fail(w, ctx, err)
			return
		}
		defaultBranch := strings.TrimSpace(p.Repository.DefaultBranch)
		h.reviewPullRequest(w, ctx, repo, prTarget{
			Number:         p.Issue.Number,
			HeadSHA:        refs.HeadSHA,
			IntoDefault:    defaultBranch != "" && refs.BaseRef == defaultBranch,
			MayHaveComment: true,
			// A recheck must pass the same trust check as the
			// pull_request event: its head repo and author come from
			// the looked-up pull request, never from the comment.
			Trust: &prTrust{Author: refs.Author, HeadRepo: refs.HeadRepo, BaseRepo: refs.BaseRepo},
		}, reviewAlways)
	case CmdApply:
		if !h.authorizeApply(w, ctx, repo, p.Issue.Number, p.Comment.User.Login) {
			return
		}
		// apply applies the default branch, never the PR head: applying
		// unmerged settings would bypass review.
		res, err := h.deps.Settings(ctx, repo, "")
		if err != nil {
			h.commentError(ctx, repo, p.Issue.Number, catalog.LoadingConfigFailed, err)
			h.fail(w, ctx, err)
			return
		}
		rep, err := reconcile(ctx, h.deps, repo, res, config.TriggerManual, false)
		if err != nil {
			h.commentError(ctx, repo, p.Issue.Number, catalog.ReconcileFailed, err)
			h.fail(w, ctx, err)
			return
		}
		_, _ = upsertStickyComment(ctx, h.deps.Client, repo, p.Issue.Number, formatApplyReport(rep, h.deps.Language))
		writeJSON(w, http.StatusOK, rep)
	}
}

// authorizeApply asks GitHub for the commenter's permission on the
// repository and refuses apply below write. The payload's
// author_association is not enough: MEMBER and COLLABORATOR include
// read-only users. A failed lookup refuses too, so an outage never
// widens who can apply. It writes the response when it refuses.
func (h *webhookHandler) authorizeApply(w http.ResponseWriter, ctx context.Context, repo config.Repo, prNumber int, login string) bool {
	perm, err := h.deps.Client.CollaboratorPermission(ctx, repo, login)
	if err != nil {
		h.deps.Logger.Warn("apply refused: permission lookup failed",
			"repo", repo.String(), "pr", prNumber, "user", login,
			"status", ghclient.StatusCode(err), "err", err)
		_, _ = upsertStickyComment(ctx, h.deps.Client, repo, prNumber, formatPermissionUnchecked(login, h.deps.Language))
		h.fail(w, ctx, err)
		return false
	}
	if !CanApply(perm) {
		role := perm.RoleName
		if role == "" {
			role = perm.Permission
		}
		_, _ = upsertStickyComment(ctx, h.deps.Client, repo, prNumber, formatPermissionTooLow(login, role, h.deps.Language))
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "rejected": "insufficient permission", "permission": role})
		return false
	}
	return true
}

// prTarget is one head of a pull request to review.
type prTarget struct {
	Number  int
	HeadSHA string
	// IntoDefault is set for a pull request into the default branch: only
	// those get a repo-settings check run.
	IntoDefault bool
	// MayHaveComment is set when the pull request may carry a sticky
	// comment from an earlier head, which a head that no longer changes
	// settings must rewrite.
	MayHaveComment bool
	// Trust, when set, is checked before a pull request that changes
	// settings reads any live state. Every caller sets it: the
	// pull_request event from the payload, a recheck and a re-run of the
	// check from the looked-up pull request.
	Trust *prTrust
}

// prTrust is what decides whether a pull request may be dry-run: who
// opened it, and where its head lives.
type prTrust struct {
	// Author is the login that opened the pull request.
	Author string
	// HeadRepo and BaseRepo are owner/name of the head's repository, empty
	// when GitHub sent none, and of the repository the pull request is in.
	HeadRepo, BaseRepo string
}

// reviewMode says whether a pull request that changes no settings still
// gets a dry run.
type reviewMode int

const (
	// reviewChanges dry-runs only a pull request that changes settings,
	// for the pull_request and re-run events.
	reviewChanges reviewMode = iota
	// reviewAlways dry-runs whatever the pull request changes, for a
	// recheck someone asked for.
	reviewAlways
)

// reviewPullRequest loads the settings at the pull request's head, dry-runs
// them, updates the sticky comment with the diff or the validation errors,
// and reports the verdict as the repo-settings check run. It writes the
// report to the HTTP response so the caller sees what was done.
func (h *webhookHandler) reviewPullRequest(w http.ResponseWriter, ctx context.Context, repo config.Repo, pr prTarget, mode reviewMode) {
	lang := h.deps.Language
	check := &prCheck{h: h, repo: repo, pr: pr.Number, headSHA: pr.HeadSHA, off: !pr.IntoDefault}
	if pr.IntoDefault {
		paths, truncated, err := h.deps.Client.PullRequestFiles(ctx, repo, pr.Number)
		if err != nil {
			check.unfinished(ctx)
			h.fail(w, ctx, err)
			return
		}
		if !changesSettings(paths, truncated) {
			// The check passes at once: a pull request that changes no
			// settings cannot break them, whatever the default branch holds.
			check.finish(ctx, conclusionSuccess, lang.Text(catalog.CheckTitleNoSettingsChanges),
				lang.Text(catalog.CheckNoSettingsChangesDetail), "")
			if mode == reviewChanges {
				h.noSettingsChanges(w, ctx, repo, pr)
				return
			}
			// The check is done; the dry run below only answers the recheck.
			check.off = true
		}
	}
	if pr.Trust == nil {
		// Every caller sets Trust; without it the bot cannot vouch for
		// the head or the author, so it refuses the check rather than
		// dry-running and publishing live state.
		h.refuseReview(w, ctx, repo, pr, check, "trusted context missing", lang.Text(catalog.CheckTitleRefusedNoTrust))
		return
	}
	if !h.trusted(w, ctx, repo, pr, check) {
		return
	}
	check.start(ctx)

	res, err := h.deps.Settings(ctx, repo, pr.HeadSHA)
	if err != nil {
		// Configuration errors from the loader are the operator's
		// problem to fix, so render them in the PR. Failures from
		// network/auth are not — they go to the HTTP response only.
		if isConfigError(err) {
			body := formatConfigErrors(err, lang)
			comment, _ := upsertStickyComment(ctx, h.deps.Client, repo, pr.Number, body)
			check.finish(ctx, conclusionFailure, lang.Text(catalog.CheckTitleInvalid), body, commentURL(comment))
			writeJSON(w, http.StatusOK, map[string]any{"received": true, "config_error": err.Error()})
			return
		}
		check.unfinished(ctx)
		h.fail(w, ctx, err)
		return
	}
	// The reconciler serializes dry runs too: reading live state while an
	// apply is half-written produces a diff against a state that never existed.
	rep, err := reconcile(ctx, h.deps, repo, res, config.TriggerWebhook, true)
	if err != nil {
		check.unfinished(ctx)
		h.fail(w, ctx, err)
		return
	}
	body := formatDryRunComment(rep, lang)
	comment, err := upsertStickyComment(ctx, h.deps.Client, repo, pr.Number, body)
	if err != nil {
		// Comment failure shouldn't fail the webhook ack — log and
		// return the report.
		h.deps.Logger.Warn("sticky comment failed", "err", err, "repo", repo.String(), "pr", pr.Number)
	}
	conclusion, title := checkVerdict(rep, lang)
	check.finish(ctx, conclusion, title, body, commentURL(comment))
	writeJSON(w, http.StatusOK, rep)
}

// trusted reports whether pr may be dry-run: its head is a branch of
// repo, and its author holds write, maintain or admin there. Otherwise it
// fails the check, writes the reason and returns false: nothing live is
// read and no comment is posted, and no later event turns the check green,
// so a fork never changes the repository's settings. A failed permission
// lookup fails the check with its trace ID, never falling back to the
// payload's author_association; a re-run looks the permission up again.
func (h *webhookHandler) trusted(w http.ResponseWriter, ctx context.Context, repo config.Repo, pr prTarget, check *prCheck) bool {
	lang := h.deps.Language
	t := pr.Trust
	base := t.BaseRepo
	if base == "" {
		base = repo.String()
	}
	if t.HeadRepo == "" || !strings.EqualFold(t.HeadRepo, base) {
		h.refuseReview(w, ctx, repo, pr, check, "pull request from a fork", lang.Text(catalog.CheckTitleRefusedFork))
		return false
	}
	if t.Author == "" {
		h.refuseReview(w, ctx, repo, pr, check, "author below write permission", lang.Text(catalog.CheckTitleRefusedAuthor))
		return false
	}
	perm, err := h.deps.Client.CollaboratorPermission(ctx, repo, t.Author)
	if err != nil {
		h.deps.Logger.Warn("dry run skipped: permission lookup failed",
			"repo", repo.String(), "pr", pr.Number, "user", t.Author,
			"status", ghclient.StatusCode(err), "err", err)
		check.unfinished(ctx)
		h.fail(w, ctx, err)
		return false
	}
	if !CanApply(perm) {
		h.refuseReview(w, ctx, repo, pr, check, "author below write permission", lang.Text(catalog.CheckTitleRefusedAuthor))
		return false
	}
	return true
}

// refuseReview fails the check of a pull request trusted refused, and
// answers the delivery with the reason.
func (h *webhookHandler) refuseReview(w http.ResponseWriter, ctx context.Context, repo config.Repo, pr prTarget, check *prCheck, reason, title string) {
	user := ""
	if pr.Trust != nil {
		user = pr.Trust.Author
	}
	h.deps.Logger.Info("dry run refused",
		"repo", repo.String(), "pr", pr.Number, "user", user, "reason", reason)
	check.finish(ctx, conclusionFailure, title, h.deps.Language.Text(catalog.CheckRefusedDetail), "")
	writeJSON(w, http.StatusOK, map[string]any{"received": true, "refused": reason})
}

// noSettingsChanges answers a pull request whose head changes no settings.
// A sticky comment left by an earlier head that did is rewritten, so it
// no longer shows a plan the pull request dropped.
func (h *webhookHandler) noSettingsChanges(w http.ResponseWriter, ctx context.Context, repo config.Repo, pr prTarget) {
	if pr.MayHaveComment {
		lang := h.deps.Language
		body := "## :white_check_mark: " + lang.Text(catalog.VerdictNoSettingsChanges) + "\n\n" +
			lang.Text(catalog.CheckNoSettingsChangesDetail) + "\n"
		if err := refreshStickyComment(ctx, h.deps.Client, repo, pr.Number, body); err != nil {
			h.deps.Logger.Warn("sticky comment failed", "err", err, "repo", repo.String(), "pr", pr.Number)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "no settings changes"})
}

// commentURL is the page of a comment, or empty when none was written.
func commentURL(c *ghclient.IssueComment) string {
	if c == nil {
		return ""
	}
	return c.HTMLURL
}

// handleCheckRun reviews the pull request again when someone re-runs the
// repo-settings check. GitHub sends rerequested only to the App that
// created the check run; other actions and other checks are acknowledged.
func (h *webhookHandler) handleCheckRun(w http.ResponseWriter, ctx context.Context, repo config.Repo, p genericPayload, payload []byte) {
	var ev github.CheckRunEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		h.writeError(w, ctx, http.StatusBadRequest, "payload_malformed", err)
		return
	}
	if ev.GetAction() != "rerequested" {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "unhandled action"})
		return
	}
	run := ev.GetCheckRun()
	if run.GetName() != checkRunName {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "another check"})
		return
	}
	h.rerun(w, ctx, repo, p, run.GetHeadSHA(), run.PullRequests)
}

// handleCheckSuite reviews the pull request again when someone re-runs
// every check of the commit, which GitHub sends as the suite's rerequested
// rather than one check_run per check.
func (h *webhookHandler) handleCheckSuite(w http.ResponseWriter, ctx context.Context, repo config.Repo, p genericPayload, payload []byte) {
	var ev github.CheckSuiteEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		h.writeError(w, ctx, http.StatusBadRequest, "payload_malformed", err)
		return
	}
	if ev.GetAction() != "rerequested" {
		writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "unhandled action"})
		return
	}
	suite := ev.GetCheckSuite()
	h.rerun(w, ctx, repo, p, suite.GetHeadSHA(), suite.PullRequests)
}

// rerun reviews headSHA again for the first of prs that merges into the
// default branch, as its pull_request event would. The re-run data GitHub
// sends carries no author and no full repository name, only each pull
// request's number, so the trust check looks the pull request up, exactly
// as a recheck does. GitHub lists no pull request for a head pushed to a
// fork, so such a re-run is acknowledged and its failed check stays.
func (h *webhookHandler) rerun(w http.ResponseWriter, ctx context.Context, repo config.Repo, p genericPayload, headSHA string, prs []*github.PullRequest) {
	defaultBranch := strings.TrimSpace(p.Repository.DefaultBranch)
	for _, pr := range prs {
		if headSHA == "" || defaultBranch == "" {
			break
		}
		refs, err := h.deps.Client.PullRequestRefs(ctx, repo, pr.GetNumber())
		if err != nil {
			check := &prCheck{h: h, repo: repo, pr: pr.GetNumber(), headSHA: headSHA}
			check.unfinished(ctx)
			h.fail(w, ctx, err)
			return
		}
		if refs.BaseRef != defaultBranch {
			continue
		}
		h.reviewPullRequest(w, ctx, repo, prTarget{
			Number: pr.GetNumber(), HeadSHA: headSHA, IntoDefault: true, MayHaveComment: true,
			Trust: &prTrust{Author: refs.Author, HeadRepo: refs.HeadRepo, BaseRepo: refs.BaseRepo},
		}, reviewChanges)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"received": true, "skipped": "no pull request into the default branch"})
}

// commentError posts what failed, the catalog entry key, with err's text.
func (h *webhookHandler) commentError(ctx context.Context, repo config.Repo, prNumber int, key catalog.Key, err error) {
	body := ":warning: " + h.deps.Language.Text(key, err.Error())
	_, _ = upsertStickyComment(ctx, h.deps.Client, repo, prNumber, body)
}

// formatDryRunComment is the body of the sticky comment we post on
// PR opens / synchronize. The formatter owns the entire body —
// including the verdict line and the apply hint — so the bot's
// sticky comment and the workflow's /api/check `summary` are
// byte-identical. No wrapper here.
func formatDryRunComment(rep *reconciler.Report, lang catalog.Language) string {
	return reconciler.FormatReportMarkdown(rep, lang)
}

// formatPermissionUnchecked is the body posted when GitHub could not
// say what permission the commenter holds, so apply was refused.
func formatPermissionUnchecked(login string, lang catalog.Language) string {
	return ":lock: " + lang.Text(catalog.PermissionUnchecked, login)
}

// formatPermissionTooLow is the body posted when the commenter's role
// is below write, so apply was refused.
func formatPermissionTooLow(login, role string, lang catalog.Language) string {
	return ":lock: " + lang.Text(catalog.PermissionTooLow, login, role)
}

// formatApplyReport is the body posted after a successful apply.
func formatApplyReport(rep *reconciler.Report, lang catalog.Language) string {
	var b strings.Builder
	b.WriteString("## " + lang.Text(catalog.ApplyTitle) + "\n\n")
	if len(rep.Applied) == 0 {
		b.WriteString(lang.Text(catalog.ApplyNothing) + "\n")
		return b.String()
	}
	ok, fail := 0, 0
	for _, r := range rep.Applied {
		if r.Success {
			ok++
		} else {
			fail++
		}
	}
	fmt.Fprintf(&b, "- :white_check_mark: %s\n", lang.Text(catalog.ApplySucceeded, ok))
	if fail > 0 {
		fmt.Fprintf(&b, "- :x: %s\n\n", lang.Text(catalog.ApplyFailed, fail))
		for _, r := range rep.Applied {
			if r.Success {
				continue
			}
			fmt.Fprintf(&b, "  - %s: %s\n", config.Fence(r.Resource), config.Fence(r.Error))
		}
	}
	return b.String()
}

// formatConfigErrors renders a friendly view of validation errors so
// the contributor sees what to fix: each issue with its line, its field
// and the code of the rule it breaks, which /api/validate returns too.
// errors.Join leaves are unwrapped.
func formatConfigErrors(err error, lang catalog.Language) string {
	var b strings.Builder
	b.WriteString("## " + lang.Text(catalog.ConfigErrorTitle) + "\n\n")
	b.WriteString(lang.Text(catalog.ConfigErrorIntro) + "\n\n")
	for _, leaf := range flattenErrors(err) {
		var ve *config.ValidationError
		if errors.As(leaf, &ve) {
			fmt.Fprintf(&b, "**`%s`**\n", ve.File)
			for _, p := range ve.Problems {
				fmt.Fprintf(&b, "- %s (`%s`)\n", config.Issue(p, lang), p.Code)
			}
			b.WriteString("\n")
			continue
		}
		fmt.Fprintf(&b, "- %s\n", leaf.Error())
	}
	b.WriteString("\n" + lang.Text(catalog.ConfigErrorOutro))
	return b.String()
}

// flattenErrors turns an errors.Join tree into a flat slice of leaves.
func flattenErrors(err error) []error {
	if err == nil {
		return nil
	}
	type joined interface{ Unwrap() []error }
	if j, ok := err.(joined); ok {
		var out []error
		for _, child := range j.Unwrap() {
			out = append(out, flattenErrors(child)...)
		}
		return out
	}
	return []error{err}
}

// isConfigError reports whether err originated in the YAML loader and
// is therefore actionable from the PR.
func isConfigError(err error) bool {
	var ve *config.ValidationError
	if errors.As(err, &ve) {
		return true
	}
	for _, leaf := range flattenErrors(err) {
		if errors.As(leaf, &ve) {
			return true
		}
	}
	return false
}

// refuse answers a delivery go-ghkit refused, with the status it chose.
func (h *webhookHandler) refuse(w http.ResponseWriter, r *http.Request, status int, err error) {
	h.writeError(w, r.Context(), status, refusalCode(err), err)
}

// refusalCode names a refusal with a stable code a caller can branch on.
func refusalCode(err error) string {
	switch {
	case errors.Is(err, webhook.ErrSignature):
		return "signature_invalid"
	case errors.Is(err, webhook.ErrTooLarge):
		return "body_too_large"
	case errors.Is(err, webhook.ErrContentType):
		return "content_type_unsupported"
	case errors.Is(err, webhook.ErrMethod):
		return "method_not_allowed"
	case errors.Is(err, webhook.ErrMalformed):
		return "delivery_malformed"
	case errors.Is(err, errWebhookUnconfigured):
		return "webhook_unconfigured"
	default:
		return "delivery_refused"
	}
}

// fail answers a delivery the service could not handle with 500.
func (h *webhookHandler) fail(w http.ResponseWriter, ctx context.Context, err error) {
	h.writeError(w, ctx, http.StatusInternalServerError, "internal_error", err)
}

// writeError answers with a generic message, a stable code and the trace
// ID, and keeps err, the reason, in the log only: GitHub shows the body in
// Recent Deliveries to whoever administers the App (http/5).
func (h *webhookHandler) writeError(w http.ResponseWriter, ctx context.Context, status int, code string, err error) {
	traceID := TraceIDFromContext(ctx)
	if h.deps.Logger != nil {
		level := slog.LevelWarn
		if status >= http.StatusInternalServerError {
			level = slog.LevelError
		}
		h.deps.Logger.Log(ctx, level, "webhook delivery not handled",
			"status", status, "code", code, "trace_id", traceID, "error", err)
	}
	writeJSON(w, status, map[string]string{
		"error":    http.StatusText(status),
		"code":     code,
		"trace_id": traceID,
	})
}
