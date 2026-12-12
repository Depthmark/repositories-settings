package ghclient

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/go-github/v76/github"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghapi"
)

// PullRequestRefs is where a pull request comes from and goes to.
type PullRequestRefs struct {
	// HeadSHA is the commit at the head of the pull request.
	HeadSHA string
	// BaseRef is the branch the pull request merges into, without
	// "refs/heads/".
	BaseRef string
}

// PullRequestRefs returns the head commit and the base branch of a pull
// request. An issue_comment payload carries neither, so a PR command looks
// them up to read the settings the pull request proposes.
func (c *Client) PullRequestRefs(ctx context.Context, repo config.Repo, number int) (PullRequestRefs, error) {
	pr, _, err := c.gh.PullRequests.Get(
		WithCall(ctx, PriorityPRCheck, repo.Owner, ghapi.RoutePullRequest),
		repo.Owner, repo.Name, number)
	if err != nil {
		return PullRequestRefs{}, fmt.Errorf("getting pull request %d: %w", number, err)
	}
	refs := PullRequestRefs{HeadSHA: pr.GetHead().GetSHA(), BaseRef: pr.GetBase().GetRef()}
	if refs.HeadSHA == "" {
		return PullRequestRefs{}, errors.New("pull request has no head SHA")
	}
	return refs, nil
}

// MaxPullRequestFiles is the most files GitHub lists for one pull request:
// a larger pull request's list is cut there, so the files past it are
// unknown.
const MaxPullRequestFiles = 3000

// PullRequestFiles returns every path a pull request adds, modifies or
// removes, and the old path of each file it renames, so a file moved out
// of a directory still counts as a change there. truncated reports a list
// cut at MaxPullRequestFiles.
func (c *Client) PullRequestFiles(ctx context.Context, repo config.Repo, number int) (paths []string, truncated bool, err error) {
	opts := &github.ListOptions{PerPage: 100}
	listed := 0
	for {
		page, resp, err := c.gh.PullRequests.ListFiles(
			WithCall(ctx, PriorityPRCheck, repo.Owner, ghapi.RoutePullRequestFiles),
			repo.Owner, repo.Name, number, opts)
		if err != nil {
			return nil, false, fmt.Errorf("listing the files of pull request %d: %w", number, err)
		}
		for _, f := range page {
			listed++
			paths = append(paths, f.GetFilename())
			if prev := f.GetPreviousFilename(); prev != "" {
				paths = append(paths, prev)
			}
		}
		if resp == nil || resp.NextPage == 0 {
			return paths, listed >= MaxPullRequestFiles, nil
		}
		opts.Page = resp.NextPage
	}
}

// RepoPermission is a user's access to one repository. Permission is
// GitHub's legacy base role (admin, write, read or none), where maintain
// maps to write and triage to read; RoleName is the role actually
// assigned, custom roles included.
type RepoPermission struct {
	Permission string
	RoleName   string
}

// CollaboratorPermission looks up user's permission on repo. GitHub
// answers from the repository's own access model, so it reflects team
// grants and base roles that a payload's author_association does not.
func (c *Client) CollaboratorPermission(ctx context.Context, repo config.Repo, user string) (RepoPermission, error) {
	lvl, _, err := c.gh.Repositories.GetPermissionLevel(
		WithCall(ctx, PriorityPRCheck, repo.Owner, ghapi.RouteCollaboratorPermission),
		repo.Owner, repo.Name, user)
	if err != nil {
		return RepoPermission{}, fmt.Errorf("getting permission of %s: %w", user, err)
	}
	return RepoPermission{Permission: lvl.GetPermission(), RoleName: lvl.GetRoleName()}, nil
}
