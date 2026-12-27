package dialogcomponents

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

// NewProgram creates the Bubbletea program for the dialog with the given name.
func NewProgram(dialogName string, testInput Option[Input], model tea.Model) *tea.Program {
	testInputData, hasTestInput := testInput.Get()
	if !hasTestInput {
		return tea.NewProgram(model)
	}
	// here we are inside an end-to-end test --> disable output rendering, disable reading from the system terminal and use only the given inputs
	if dialogName != testInputData.StepName {
		panic(fmt.Sprintf("mismatching dialog names: want %q but have %q", dialogName, testInputData.StepName))
	}
	program := tea.NewProgram(model, tea.WithInput(nil), tea.WithoutRenderer())
	go func() {
		for _, message := range testInputData.Messages {
			program.Send(message)
		}
	}()
	return program
}
