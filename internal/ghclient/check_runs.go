package ghclient

import (
	"context"
	"fmt"

	"github.com/google/go-github/v76/github"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghapi"
)

// CheckRun is what the service writes on a check run. An empty
// Conclusion writes a run in progress; any other value completes it.
type CheckRun struct {
	Name       string
	HeadSHA    string
	Conclusion string
	Title      string
	Summary    string
}

// The statuses of a check run the service writes.
const (
	checkStatusInProgress = "in_progress"
	checkStatusCompleted  = "completed"
)

// status is the check run status GitHub expects beside run's conclusion:
// a conclusion without status "completed" is refused.
func (run CheckRun) status() string {
	if run.Conclusion == "" {
		return checkStatusInProgress
	}
	return checkStatusCompleted
}

// output is nil for a run with no title, since GitHub refuses an output
// without one.
func (run CheckRun) output() *github.CheckRunOutput {
	if run.Title == "" {
		return nil
	}
	return &github.CheckRunOutput{Title: github.Ptr(run.Title), Summary: github.Ptr(run.Summary)}
}

// conclusion is nil for a run in progress.
func (run CheckRun) conclusion() *string {
	if run.Conclusion == "" {
		return nil
	}
	return github.Ptr(run.Conclusion)
}

// CreateCheckRun writes run at its head commit and returns the new check
// run's ID. It needs the App's checks: write permission.
func (c *Client) CreateCheckRun(ctx context.Context, repo config.Repo, run CheckRun) (int64, error) {
	created, _, err := c.gh.Checks.CreateCheckRun(
		WithCall(ctx, PriorityPRCheck, repo.Owner, ghapi.RouteCheckRuns),
		repo.Owner, repo.Name, github.CreateCheckRunOptions{
			Name:       run.Name,
			HeadSHA:    run.HeadSHA,
			Status:     github.Ptr(run.status()),
			Conclusion: run.conclusion(),
			Output:     run.output(),
		})
	if err != nil {
		return 0, fmt.Errorf("creating check run %s: %w", run.Name, err)
	}
	return created.GetID(), nil
}

// UpdateCheckRun rewrites the check run id with run; run.HeadSHA is not
// sent, since a check run never moves to another commit.
func (c *Client) UpdateCheckRun(ctx context.Context, repo config.Repo, id int64, run CheckRun) error {
	_, _, err := c.gh.Checks.UpdateCheckRun(
		WithCall(ctx, PriorityPRCheck, repo.Owner, ghapi.RouteCheckRunsID),
		repo.Owner, repo.Name, id, github.UpdateCheckRunOptions{
			Name:       run.Name,
			Status:     github.Ptr(run.status()),
			Conclusion: run.conclusion(),
			Output:     run.output(),
		})
	if err != nil {
		return fmt.Errorf("updating check run %d: %w", id, err)
	}
	return nil
}
