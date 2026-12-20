package bitbucketcloud_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/bitbucketcloud"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/shoenig/test/must"
)

func TestParsePullRequest(t *testing.T) {
	t.Parallel()

	newPullRequest := func() map[string]any {
		return map[string]any{
			"close_source_branch": true,
			"description":         "body",
			"destination": map[string]any{
				"branch": map[string]any{
					"name": "main",
				},
			},
			"draft": false,
			"id":    float64(123),
			"links": map[string]any{
				"html": map[string]any{
					"href": "https://bitbucket.org/org/repo/pull-requests/123",
				},
			},
			"source": map[string]any{
				"branch": map[string]any{
					"name": "feature",
				},
			},
			"state": "OPEN",
			"title": "title",
		}
	}

	t.Run("no reviewers", func(t *testing.T) {
		t.Parallel()
		give := newPullRequest()
		have, err := bitbucketcloud.ParsePullRequest(give)
		must.NoError(t, err)
		must.Eq(t, []string{}, have.Reviewers)
	})

	t.Run("reviewer without UUID", func(t *testing.T) {
		t.Parallel()
		give := newPullRequest()
		give["reviewers"] = []any{
			map[string]any{"account_id": "account-1"},
		}
		_, err := bitbucketcloud.ParsePullRequest(give)
		must.Error(t, err)
	})

	t.Run("reviewers", func(t *testing.T) {
		t.Parallel()
		give := newPullRequest()
		give["reviewers"] = []any{
			map[string]any{"account_id": "account-1", "uuid": "{reviewer-1}"},
			map[string]any{"uuid": "{reviewer-2}"},
		}
		have, err := bitbucketcloud.ParsePullRequest(give)
		must.NoError(t, err)
		want := forgedomain.BitbucketCloudProposalData{
			Active:            true,
			Body:              forgedomain.NewProposalBodyOpt("body"),
			CloseSourceBranch: true,
			Draft:             false,
			MergeWithAPI:      false,
			Number:            123,
			Reviewers:         []string{"{reviewer-1}", "{reviewer-2}"},
			Source:            "feature",
			Target:            "main",
			Title:             "title",
			URL:               "https://bitbucket.org/org/repo/pull-requests/123",
		}
		must.Eq(t, want, have)
	})
}

func TestParsePullRequestResponse(t *testing.T) {
	t.Parallel()

	t.Run("declined proposal", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "load_proposal_declined.jsonc")
		have, err := bitbucketcloud.ParsePullRequestResponse(give)
		must.NoError(t, err)
		want := forgedomain.BitbucketCloudProposalData{
			Active:            false,
			Body:              forgedomain.NewProposalBodyOpt("* Changes in branch 1\n* Changes in branch 2\n* File 2b\n\n\u200c"),
			CloseSourceBranch: false,
			Draft:             false,
			MergeWithAPI:      false,
			Number:            12,
			Reviewers:         []string{},
			Source:            "branch-2a",
			Target:            "main",
			Title:             "Branch 2a",
			URL:               "https://bitbucket.org/git-town-qa/test-repo/pull-requests/12",
		}
		must.Eq(t, want, have)
	})

	t.Run("open proposal", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "load_proposal_open.jsonc")
		have, err := bitbucketcloud.ParsePullRequestResponse(give)
		must.NoError(t, err)
		want := forgedomain.BitbucketCloudProposalData{
			Active:            true,
			Body:              forgedomain.NewProposalBodyOpt("Description for the PR"),
			CloseSourceBranch: false,
			Draft:             false,
			MergeWithAPI:      false,
			Number:            2,
			Reviewers:         []string{},
			Source:            "branch-1c",
			Target:            "main",
			Title:             "1 -> main",
			URL:               "https://bitbucket.org/git-town-qa/test-repo/pull-requests/2",
		}
		must.Eq(t, want, have)
	})

	t.Run("unexpected data structure", func(t *testing.T) {
		t.Parallel()
		_, err := bitbucketcloud.ParsePullRequestResponse([]any{})
		must.Error(t, err)
	})
}

func TestParsePullRequestsResponse(t *testing.T) {
	t.Parallel()

	t.Run("find proposal: no proposals", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "find_proposal_none.jsonc")
		have, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.NoError(t, err)
		must.Eq(t, []forgedomain.BitbucketCloudProposalData{}, have)
	})

	t.Run("find proposal: only inactive proposals", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "find_proposal_inactive.jsonc")
		have, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.NoError(t, err)
		must.Eq(t, []forgedomain.BitbucketCloudProposalData{}, have)
	})

	t.Run("find proposal: open proposal", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "find_proposal_open.jsonc")
		have, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.NoError(t, err)
		want := []forgedomain.BitbucketCloudProposalData{
			{
				Active:            true,
				Body:              forgedomain.NewProposalBodyOpt("description for the proposal"),
				CloseSourceBranch: false,
				Draft:             false,
				MergeWithAPI:      false,
				Number:            4,
				Reviewers:         []string{},
				Source:            "branch-2a",
				Target:            "branch-1c",
				Title:             "proposal for branch 2",
				URL:               "https://bitbucket.org/git-town-qa/test-repo/pull-requests/4",
			},
		}
		must.Eq(t, want, have)
	})

	t.Run("nil response", func(t *testing.T) {
		t.Parallel()
		have, err := bitbucketcloud.ParsePullRequestsResponse(nil)
		must.NoError(t, err)
		must.Eq(t, []forgedomain.BitbucketCloudProposalData{}, have)
	})

	t.Run("pull request with unexpected data structure", func(t *testing.T) {
		t.Parallel()
		give := map[string]any{
			"values": []any{"zonk"},
		}
		_, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.Error(t, err)
	})

	t.Run("response without values", func(t *testing.T) {
		t.Parallel()
		give := map[string]any{
			"size": float64(0),
		}
		_, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.Error(t, err)
	})

	t.Run("search proposals: no proposals", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "search_proposals_none.jsonc")
		have, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.NoError(t, err)
		must.Eq(t, []forgedomain.BitbucketCloudProposalData{}, have)
	})

	t.Run("search proposals: open, declined, and merged proposals", func(t *testing.T) {
		t.Parallel()
		give := loadGoldenFile(t, "search_proposals.jsonc")
		have, err := bitbucketcloud.ParsePullRequestsResponse(give)
		must.NoError(t, err)
		want := []forgedomain.BitbucketCloudProposalData{
			{
				Active:            true,
				Body:              forgedomain.NewProposalBodyOpt(""),
				CloseSourceBranch: false,
				Draft:             false,
				MergeWithAPI:      false,
				Number:            1,
				Reviewers:         []string{},
				Source:            "branch-2b",
				Target:            "branch-1c",
				Title:             "2b -> 1",
				URL:               "https://bitbucket.org/git-town-qa/test-repo/pull-requests/1",
			},
		}
		must.Eq(t, want, have)
	})

	t.Run("unexpected data structure", func(t *testing.T) {
		t.Parallel()
		_, err := bitbucketcloud.ParsePullRequestsResponse([]any{})
		must.Error(t, err)
	})
}

// loadGoldenFile provides the parsed content of the given golden file in the "testdata" folder.
// These files contain real responses from the Bitbucket Cloud API.
// To update them, run "make bitbucketcloud-golden-files".
func loadGoldenFile(t *testing.T, fileName string) map[string]any {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", fileName))
	must.NoError(t, err)
	var result map[string]any
	must.NoError(t, json.Unmarshal(removeCommentLines(content), &result))
	return result
}

// removeCommentLines removes the lines starting with "//" from the given JSONC content,
// so that it can be parsed as JSON.
func removeCommentLines(content []byte) []byte {
	lines := strings.Split(string(content), "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "//") {
			result = append(result, line)
		}
	}
	return []byte(strings.Join(result, "\n"))
}
