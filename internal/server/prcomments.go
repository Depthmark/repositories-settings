package server

import (
	"context"
	"strings"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
)

// stickyMarker tags every comment the bot manages so subsequent runs
// can find and update the same comment instead of stacking new ones.
// HTML comments are invisible in rendered markdown but trivially
// greppable in the raw body.
const stickyMarker = "<!-- repo-settings:sticky -->"

// upsertStickyComment posts body as a PR comment, replacing the bot's
// existing sticky comment if one is present. Returns the comment as
// GitHub now holds it, so a check run can link to it.
func upsertStickyComment(
	ctx context.Context,
	cl *ghclient.Client,
	repo config.Repo,
	prNumber int,
	body string,
) (*ghclient.IssueComment, error) {
	full := stickyMarker + "\n" + body
	existing, err := findStickyComment(ctx, cl, repo, prNumber)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return cl.UpdateIssueComment(ctx, repo, existing.ID, full)
	}
	return cl.CreateIssueComment(ctx, repo, prNumber, full)
}

// refreshStickyComment rewrites the bot's sticky comment with body when
// one exists, and posts nothing otherwise: a pull request that never had
// a comment does not get one for saying nothing changed.
func refreshStickyComment(
	ctx context.Context,
	cl *ghclient.Client,
	repo config.Repo,
	prNumber int,
	body string,
) error {
	existing, err := findStickyComment(ctx, cl, repo, prNumber)
	if err != nil || existing == nil {
		return err
	}
	_, err = cl.UpdateIssueComment(ctx, repo, existing.ID, stickyMarker+"\n"+body)
	return err
}

// findStickyComment returns the bot's existing sticky comment on the
// PR, or nil if none exists. We match purely on the marker — ownership
// is enforced by the App's installation token, so other users can't
// fake a sticky.
func findStickyComment(
	ctx context.Context,
	cl *ghclient.Client,
	repo config.Repo,
	prNumber int,
) (*ghclient.IssueComment, error) {
	comments, err := cl.ListIssueComments(ctx, repo, prNumber)
	if err != nil {
		return nil, err
	}
	for i := range comments {
		c := comments[i]
		if strings.Contains(c.Body, stickyMarker) {
			return &c, nil
		}
	}
	return nil, nil
}
