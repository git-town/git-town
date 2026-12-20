package forgedomain_test

import (
	"encoding/json"
	"testing"

	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/shoenig/test/must"
)

func TestBitbucketCloudProposalData(t *testing.T) {
	t.Parallel()

	t.Run("MarshalJSON", func(t *testing.T) {
		t.Parallel()
		data := forgedomain.BitbucketCloudProposalData{
			Active:            true,
			Body:              forgedomain.NewProposalBodyOpt("body"),
			CloseSourceBranch: true,
			Draft:             true,
			MergeWithAPI:      true,
			Number:            123,
			Reviewers:         []string{"{reviewer-1}", "{reviewer-2}"},
			Source:            "source",
			Target:            "target",
			Title:             "title",
			URL:               "url",
		}
		serialized, err := json.MarshalIndent(data, "", "  ")
		must.NoError(t, err)
		want := `
{
  "Active": true,
  "Body": "body",
  "MergeWithAPI": true,
  "Number": 123,
  "Source": "source",
  "Target": "target",
  "Title": "title",
  "URL": "url",
  "CloseSourceBranch": true,
  "Draft": true,
  "Reviewers": [
    "{reviewer-1}",
    "{reviewer-2}"
  ]
}`[1:]
		must.EqOp(t, want, string(serialized))

		var data2 forgedomain.BitbucketCloudProposalData
		must.NoError(t, json.Unmarshal(serialized, &data2))
		must.Eq(t, data, data2)
		must.True(t, data2.CloseSourceBranch)
		must.True(t, data2.Draft)
		must.Eq(t, []string{"{reviewer-1}", "{reviewer-2}"}, data2.Reviewers)
	})

	t.Run("MarshalJSON without reviewers", func(t *testing.T) {
		t.Parallel()
		data := forgedomain.BitbucketCloudProposalData{
			Active:            true,
			Body:              forgedomain.NewProposalBodyOpt("body"),
			CloseSourceBranch: false,
			Draft:             false,
			MergeWithAPI:      true,
			Number:            123,
			Reviewers:         []string{"reviewer-1", "reviewer-2"},
			Source:            "source",
			Target:            "target",
			Title:             "title",
			URL:               "url",
		}
		serialized, err := json.MarshalIndent(data, "", "  ")
		must.NoError(t, err)
		want := `
{
  "Active": true,
  "Body": "body",
  "MergeWithAPI": true,
  "Number": 123,
  "Source": "source",
  "Target": "target",
  "Title": "title",
  "URL": "url",
  "CloseSourceBranch": false,
  "Draft": false,
  "Reviewers": [
    "reviewer-1",
    "reviewer-2"
  ]
}`[1:]
		must.EqOp(t, want, string(serialized))

		var data2 forgedomain.BitbucketCloudProposalData
		must.NoError(t, json.Unmarshal(serialized, &data2))
		must.Eq(t, data, data2)
		must.Eq(t, []string{"reviewer-1", "reviewer-2"}, data2.Reviewers)
	})
}
