package server

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/diff"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/metrics"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
)

// checkRunName is the check repo-settings reports on each pull request
// into the default branch. A ruleset requires the check by this name and
// the App's integration ID, so renaming it unblocks nothing and blocks
// every pull request of every repository that requires it.
const checkRunName = "repo-settings"

// maxCheckSummary is GitHub's limit on a check run's output.summary, in
// characters. The cut counts bytes, and a character is at least one
// byte, so a summary cut to it always fits.
const maxCheckSummary = 65535

// The check run conclusions the service reports. A required check passes
// on success and neutral, and blocks the merge on failure.
const (
	conclusionSuccess = "success"
	conclusionNeutral = "neutral"
	conclusionFailure = "failure"
)

// changesSettings reports whether a pull request's files touch the
// settings directory. A list GitHub cut counts as a change: the files
// past the cut are unknown, and skipping them could pass a pull request
// that changes settings.
func changesSettings(paths []string, truncated bool) bool {
	if truncated {
		return true
	}
	for _, p := range paths {
		if strings.HasPrefix(p, config.SettingsDirPrefix) {
			return true
		}
	}
	return false
}

// checkVerdict is the conclusion and the title a check run gives a
// dry-run report: failure when a lane failed or org policy refused the
// run, neutral when changes apply on merge, success when the settings
// already match.
func checkVerdict(rep *reconciler.Report, lang catalog.Language) (conclusion, title string) {
	if anyLaneFailed(rep.Applied) {
		return conclusionFailure, lang.Text(catalog.CheckTitleBlocked)
	}
	changes := 0
	for _, d := range rep.Diffs {
		if d.Action != diff.Noop {
			changes++
		}
	}
	if changes > 0 {
		return conclusionNeutral, lang.Text(catalog.CheckTitleChangesOnMerge, changes)
	}
	return conclusionSuccess, lang.Text(catalog.CheckTitleSettingsMatch)
}

// cutSummary keeps summary within GitHub's limit. A longer summary is cut
// on a character boundary and ends with a note that links to the sticky
// comment, which commentURL names; an empty commentURL leaves the link out.
func cutSummary(summary, commentURL string, lang catalog.Language) string {
	if len(summary) <= maxCheckSummary {
		return summary
	}
	note := "\n\n" + lang.Text(catalog.CheckSummaryCut)
	if commentURL != "" {
		note += " " + lang.Text(catalog.CheckSummaryCutLink, commentURL)
	}
	cut := maxCheckSummary - len(note)
	for cut > 0 && !utf8.RuneStart(summary[cut]) {
		cut--
	}
	return summary[:cut] + note
}

// prCheck is the repo-settings check run of one pull request head. GitHub
// creates it on the first write; an off check writes nothing.
type prCheck struct {
	h       *webhookHandler
	repo    config.Repo
	pr      int
	headSHA string
	// id is the check run GitHub created, or 0 before the first write.
	id int64
	// off is set for a pull request that gets no check run, and once
	// GitHub refused a write, since it then refuses every later one.
	off bool
}

// start marks the check in progress, so a reviewer sees it running while
// the dry run reads the live state.
func (c *prCheck) start(ctx context.Context) {
	if c.off {
		return
	}
	id, err := c.h.deps.Client.CreateCheckRun(ctx, c.repo, ghclient.CheckRun{Name: checkRunName, HeadSHA: c.headSHA})
	if err != nil {
		c.notReported(ctx, err)
		return
	}
	c.id = id
}

// finish completes the check. A check that start could not create is
// created completed, so one failed write does not leave it missing.
func (c *prCheck) finish(ctx context.Context, conclusion, title, summary, commentURL string) {
	if c.off {
		return
	}
	run := ghclient.CheckRun{
		Name:       checkRunName,
		HeadSHA:    c.headSHA,
		Conclusion: conclusion,
		Title:      title,
		Summary:    cutSummary(summary, commentURL, c.h.deps.Language),
	}
	var err error
	if c.id == 0 {
		_, err = c.h.deps.Client.CreateCheckRun(ctx, c.repo, run)
	} else {
		err = c.h.deps.Client.UpdateCheckRun(ctx, c.repo, c.id, run)
	}
	if err != nil {
		c.notReported(ctx, err)
		return
	}
	metrics.PRCheckTotal.WithLabelValues(conclusion).Inc()
}

// unfinished fails the check of a dry run that could not finish, with the
// trace ID that finds its reason in the log: a required check fails closed.
func (c *prCheck) unfinished(ctx context.Context) {
	slug := c.h.deps.AppSlug
	if slug == "" {
		slug = checkRunName
	}
	lang := c.h.deps.Language
	c.finish(ctx, conclusionFailure, lang.Text(catalog.CheckTitleUnfinished),
		lang.Text(catalog.CheckUnfinishedDetail, TraceIDFromContext(ctx), slug), "")
}

// notReported logs a check run GitHub did not write. The pull request
// keeps its sticky comment, so the delivery still succeeds. A 403 is an
// installation that has not accepted checks: write, which refuses every
// later write too, so the check turns off.
func (c *prCheck) notReported(ctx context.Context, err error) {
	status := ghclient.StatusCode(err)
	msg := "check run not reported"
	if status == http.StatusForbidden {
		c.off = true
		msg = "check run refused: accept the checks: write permission on the installation"
	}
	c.h.deps.Logger.WarnContext(ctx, msg,
		"repo", c.repo.String(), "pr", c.pr, "head_sha", c.headSHA,
		"status", status, "trace_id", TraceIDFromContext(ctx), "err", err)
}
