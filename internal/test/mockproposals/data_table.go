package mockproposals

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	"github.com/git-town/git-town/v24/internal/test/helpers"
	"github.com/git-town/git-town/v24/pkg/asserts"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

func FromGherkinTable(table *godog.Table, lineage configdomain.Lineage) []forgedomain.ProposalData {
	result := make([]forgedomain.ProposalData, 0, len(table.Rows)-1)
	headers := helpers.TableFields(table)
	for r := 1; r < len(table.Rows); r++ {
		row := table.Rows[r]
		id := Some(r)
		source := None[gitdomain.LocalBranchName]()
		target := None[gitdomain.LocalBranchName]()
		title := None[forgedomain.ProposalTitle]()
		body := None[forgedomain.ProposalBody]()
		url := None[string]()
		for f, field := range row.Cells {
			switch headers[f] {
			case "ID":
				id = Some(asserts.NoError1(strconv.Atoi(field.Value)))
			case "SOURCE BRANCH":
				source = Some(gitdomain.LocalBranchNameOrPanic(stringss.Trimmed(field.Value))) // Gherkin already trims the value in cell.Value
			case "TARGET BRANCH":
				target = Some(gitdomain.LocalBranchNameOrPanic(stringss.Trimmed(field.Value))) // Gherkin already trims the value in cell.Value
			case "TITLE":
				title = Some(forgedomain.ProposalTitle(field.Value))
			case "BODY":
				body = Some(forgedomain.ProposalBody(field.Value))
			case "URL":
				url = Some(field.Value)
			}
		}
		if source.IsNone() {
			panic("please provide the source branch")
		}
		if target.IsNone() {
			parent, hasParent := lineage.Parent(source.GetOrPanic()).Get()
			if !hasParent {
				panic(fmt.Sprintf("branch %q has no parent", source.GetOrPanic()))
			}
			target = Some(parent)
		}
		if title.IsNone() {
			title = Some(forgedomain.ProposalTitle(fmt.Sprintf("Proposal from %s to %s", source.GetOrPanic(), target.GetOrPanic())))
		}
		result = append(result, forgedomain.ProposalData{
			Active:       true,
			Body:         body,
			MergeWithAPI: true,
			Number:       forgedomain.ProposalNumber(id.GetOrPanic()),
			Source:       source.GetOrPanic(),
			Target:       target.GetOrPanic(),
			Title:        title.GetOrZero(),
			URL:          url.GetOrZero(),
		})
	}
	return result
}

func ToDocString(proposals []forgedomain.ProposalData) string {
	result := strings.Builder{}
	for proposalIndex, proposal := range proposals {
		if proposalIndex > 0 {
			result.WriteString("\n")
		}
		result.WriteString("url:")
		if proposal.URL != "" {
			result.WriteString(" ")
			result.WriteString(proposal.URL)
		}
		result.WriteString("\nnumber: ")
		result.WriteString(proposal.Number.String())
		result.WriteString("\nsource: ")
		result.WriteString(proposal.Source.String())
		result.WriteString("\ntarget: ")
		result.WriteString(proposal.Target.String())
		result.WriteString("\nbody:\n")
		if body, hasBody := proposal.Body.Get(); hasBody {
			bodyText := strings.TrimRight(body.String(), "\r\n")
			result.WriteString(stringss.IndentLines(bodyText, 2))
		}
		result.WriteString("\n")
	}
	return strings.TrimSpace(result.String())
}
