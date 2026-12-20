// This tool downloads responses from the Bitbucket Cloud API
// and stores them as golden files for the unit tests
// of the Bitbucket Cloud connector in internal/forge/bitbucketcloud.
//
// It sends the same requests that the Bitbucket Cloud connector sends
// against a public test repository.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// the Bitbucket Cloud repository to download the test data from
	repositoryURL = "https://api.bitbucket.org/2.0/repositories/git-town-qa/test-repo"

	// the comment at the top of each golden file
	header = "// Auto-generated. To update, run: make bitbucketcloud-golden-files\n"

	// the folder, relative to the Git Town root folder, to store the golden files in
	targetFolder = "internal/forge/bitbucketcloud/testdata"
)

// a request to the Bitbucket Cloud API and the golden file that stores its response
type download struct {
	fileName string // name of the golden file
	url      string // URL to request
}

// the API requests whose responses this tool stores as golden files
func downloads() []download {
	return []download{
		{
			// FindProposal for a branch that has an open proposal
			fileName: "find_proposal_open.jsonc",
			url:      pullRequestsListURL(`source.branch.name = "branch-2a" AND destination.branch.name = "branch-1c"`),
		},
		{
			// FindProposal for a branch that has only declined and merged proposals
			fileName: "find_proposal_inactive.jsonc",
			url:      pullRequestsListURL(`source.branch.name = "branch-2b" AND destination.branch.name = "branch-2a"`),
		},
		{
			// FindProposal for a branch that has no proposals
			fileName: "find_proposal_none.jsonc",
			url:      pullRequestsListURL(`source.branch.name = "zonk" AND destination.branch.name = "main"`),
		},
		{
			// SearchProposals for a branch that has open, declined, and merged proposals
			fileName: "search_proposals.jsonc",
			url:      pullRequestsListURL(`source.branch.name = "branch-2b"`),
		},
		{
			// SearchProposals for a branch that has no proposals
			fileName: "search_proposals_none.jsonc",
			url:      pullRequestsListURL(`source.branch.name = "zonk"`),
		},
		{
			// loading an open proposal
			fileName: "load_proposal_open.jsonc",
			url:      pullRequestURL(2),
		},
		{
			// loading a declined proposal
			fileName: "load_proposal_declined.jsonc",
			url:      pullRequestURL(12),
		},
	}
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: bitbucketcloud_golden_files <Git Town root folder>")
		os.Exit(1)
	}
	folder := filepath.Join(os.Args[1], filepath.FromSlash(targetFolder))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	client := http.Client{Timeout: 30 * time.Second}
	for _, request := range downloads() {
		fmt.Printf("%s ... ", request.fileName)
		content, err := fetch(client, request.url)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		formatted, err := formatGoldenFile(content)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(folder, request.fileName), formatted, 0o600); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("ok")
	}
}

// fetch provides the body of the response to a GET request to the given URL
func fetch(client http.Client, requestURL string) ([]byte, error) {
	response, err := client.Get(requestURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %s: %s", requestURL, response.Status, body)
	}
	return body, nil
}

// formatGoldenFile provides the content of a golden file for the given JSON response:
// a header comment followed by the indented JSON, so that golden files are readable and diffable
func formatGoldenFile(content []byte) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString(header)
	if err := json.Indent(&buffer, content, "", "  "); err != nil {
		return nil, err
	}
	buffer.WriteString("\n")
	return buffer.Bytes(), nil
}

// pullRequestURL provides the URL to load the pull request with the given number,
// the same way the go-bitbucket library does it in PullRequests.Get
func pullRequestURL(number int) string {
	return fmt.Sprintf("%s/pullrequests/%d", repositoryURL, number)
}

// pullRequestsListURL provides the URL to list pull requests matching the given query,
// the same way the go-bitbucket library does it in PullRequests.List
// when called by the Bitbucket Cloud connector.
func pullRequestsListURL(query string) string {
	values := url.Values{}
	// The connector requests the states "open" and "new",
	// but go-bitbucket overwrites earlier states with later ones,
	// so the API receives only the last one.
	values.Set("state", "new")
	values.Set("q", query)
	// go-bitbucket encodes "~" this way
	encoded := strings.ReplaceAll(values.Encode(), "~", "%7E")
	return repositoryURL + "/pullrequests/?" + encoded
}
