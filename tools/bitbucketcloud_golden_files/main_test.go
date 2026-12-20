package main

import (
	"testing"
)

func TestFormatGoldenFile(t *testing.T) {
	t.Parallel()

	t.Run("adds a header and indents the given JSON", func(t *testing.T) {
		t.Parallel()
		have, err := formatGoldenFile([]byte(`{"values": [{"id": 1}], "size": 1}`))
		if err != nil {
			t.Fatal(err)
		}
		want := "// Auto-generated. To update, run: make bitbucketcloud-golden-files\n{\n  \"values\": [\n    {\n      \"id\": 1\n    }\n  ],\n  \"size\": 1\n}\n"
		if string(have) != want {
			t.Errorf("have %q, want %q", have, want)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		t.Parallel()
		_, err := formatGoldenFile([]byte(`<html>`))
		if err == nil {
			t.Error("expected an error")
		}
	})
}

func TestPullRequestURL(t *testing.T) {
	t.Parallel()
	have := pullRequestURL(12)
	want := "https://api.bitbucket.org/2.0/repositories/git-town-qa/test-repo/pullrequests/12"
	if have != want {
		t.Errorf("have %q, want %q", have, want)
	}
}

func TestPullRequestsListURL(t *testing.T) {
	t.Parallel()
	have := pullRequestsListURL(`source.branch.name = "feature"`)
	want := "https://api.bitbucket.org/2.0/repositories/git-town-qa/test-repo/pullrequests/?q=source.branch.name+%3D+%22feature%22&state=new"
	if have != want {
		t.Errorf("have %q, want %q", have, want)
	}
}
