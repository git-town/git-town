package dialogcomponents_test

import (
	"io"
	"os"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/git-town/git-town/v24/internal/cli/dialog/dialogcomponents"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

//nolint:paralleltest // replaces os.Stdout
func TestNewProgram(t *testing.T) {
	t.Run("mismatching dialog name", func(t *testing.T) {
		testInput := dialogcomponents.Input{
			Messages: []tea.Msg{},
			StepName: "other-dialog",
		}
		defer func() {
			must.EqOp(t, `mismatching dialog names: want "test-dialog" but have "other-dialog"`, recover())
		}()
		dialogcomponents.NewProgram("test-dialog", Some(testInput), testModel{submitted: false})
	})

	t.Run("with test input", func(t *testing.T) {
		testInput := dialogcomponents.Input{
			Messages: []tea.Msg{
				tea.KeyMsg{Type: tea.KeyEnter},
			},
			StepName: "test-dialog",
		}
		var dialogResult tea.Model
		output := captureStdout(t, func() {
			program := dialogcomponents.NewProgram("test-dialog", Some(testInput), testModel{submitted: false})
			var err error
			dialogResult, err = program.Run()
			must.NoError(t, err)
		})
		must.True(t, dialogResult.(testModel).submitted)
		must.EqOp(t, "", output)
	})
}

// testModel is a minimal dialog that always renders content, even after it ends.
// A program that renders it therefore deterministically prints this content when it shuts down.
type testModel struct {
	submitted bool
}

func (self testModel) Init() tea.Cmd {
	return nil
}

func (self testModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) { //nolint:ireturn
	if keyMsg, isKeyMsg := msg.(tea.KeyMsg); isKeyMsg && keyMsg.Type == tea.KeyEnter {
		self.submitted = true
		return self, tea.Quit
	}
	return self, nil
}

func (self testModel) View() string {
	return "test dialog content"
}

// captureStdout provides everything the given function writes to STDOUT.
func captureStdout(t *testing.T, function func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	must.NoError(t, err)
	originalStdout := os.Stdout
	os.Stdout = writer
	defer func() {
		os.Stdout = originalStdout
	}()
	function()
	must.NoError(t, writer.Close())
	output, err := io.ReadAll(reader)
	must.NoError(t, err)
	return string(output)
}
