package status

import (
	"cmp"
	"fmt"
	"time"

	"github.com/git-town/git-town/v24/internal/browser/browserdomain"
	"github.com/git-town/git-town/v24/internal/cli"
	"github.com/git-town/git-town/v24/internal/cli/clidomain"
	"github.com/git-town/git-town/v24/internal/cli/flags"
	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/cmd/cmdhelpers"
	"github.com/git-town/git-town/v24/internal/config/cliconfig"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/execute"
	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/spf13/cobra"
)

const statusDesc = "Displays or resets the current suspended Git Town command"

func RootCommand() *cobra.Command {
	addFormatFlag, readFormatFlag := flags.Format()
	addPendingFlag, readPendingFlag := flags.Pending()
	addVerboseFlag, readVerboseFlag := flags.Verbose()
	cmd := cobra.Command{
		Args:    cobra.NoArgs,
		GroupID: cmdhelpers.GroupIDErrors,
		Long:    cmdhelpers.Long(statusDesc),
		RunE: func(cmd *cobra.Command, _ []string) error {
			format, errFormat := readFormatFlag(cmd)
			pending, errPending := readPendingFlag(cmd)
			verbose, errVerbose := readVerboseFlag(cmd)
			if err := cmp.Or(errFormat, errPending, errVerbose); err != nil {
				return err
			}
			if cmd.Flags().Changed(flags.FormatLong) {
				for _, conflicting := range []string{"pending", "verbose"} {
					if cmd.Flags().Changed(conflicting) {
						return fmt.Errorf(messages.StatusFormatConflict, conflicting)
					}
				}
			}
			if format.IsSome() {
				verbose = Some(configdomain.Verbose(false))
			}
			cliConfig := cliconfig.New(cliconfig.NewArgs{
				AutoResolve:       None[configdomain.AutoResolve](),
				AutoSync:          None[configdomain.AutoSync](),
				BrowserEnabled:    None[browserdomain.BrowserEnabled](),
				BrowserExecutable: None[browserdomain.BrowserExecutable](),
				Detached:          None[configdomain.Detached](),
				DisplayTypes:      None[configdomain.DisplayTypes](),
				DryRun:            None[configdomain.DryRun](),
				IgnoreUncommitted: None[configdomain.IgnoreUncommitted](),
				Interactive:       None[clidomain.Interactive](),
				Order:             None[configdomain.Order](),
				PushBranches:      None[configdomain.PushBranches](),
				Stash:             None[configdomain.Stash](),
				Verbose:           verbose,
			})
			return executeStatus(cliConfig, pending, format)
		},
		Short: statusDesc,
		Use:   "status",
	}
	addFormatFlag(&cmd)
	addPendingFlag(&cmd)
	addVerboseFlag(&cmd)
	cmd.AddCommand(resetRunstateCommand())
	cmd.AddCommand(showRunstateCommand())
	return &cmd
}

func displayFinishedStatus(state runstate.RunState, pending configdomain.Pending) {
	if !pending {
		fmt.Printf(messages.PreviousCommandFinished, state.Command)
		fmt.Println(messages.UndoMessage)
	}
}

type displayStatusData struct {
	filepath runstate.FilePath
	state    Option[runstate.RunState] // content of the runstate file
}

func displayStatus(data displayStatusData, pending configdomain.Pending, gitCommands git.Commands, backend subshelldomain.Querier) {
	state, hasState := data.state.Get()
	if !hasState {
		if !pending {
			fmt.Println(messages.StatusFileNotFound)
		}
		return
	}
	if state.IsFinished() {
		displayFinishedStatus(state, pending)
	} else {
		displayUnfinishedStatus(state, pending, gitCommands, backend)
	}
}

func displayUnfinishedStatus(state runstate.RunState, pending configdomain.Pending, gitCommands git.Commands, backend subshelldomain.Querier) {
	unfinishedDetails, hasUnfinishedDetails := state.UnfinishedDetails.Get()
	if pending {
		if hasUnfinishedDetails {
			fmt.Print(state.Command)
		}
		return
	}
	if hasUnfinishedDetails {
		timeDiff := time.Since(unfinishedDetails.EndTime)
		fmt.Printf(messages.PreviousCommandProblem, state.Command, timeDiff)
	}
	if state.HasAbortProgram() {
		fmt.Println(messages.UndoMessage)
	}
	if state.HasRunProgram() {
		fmt.Println(messages.ContinueMessage)
	}
	if state.CanRecommendSkip(gitCommands, backend) {
		fmt.Println(messages.SkipMessage)
	}
}

func executeStatus(cliConfig configdomain.PartialConfig, pending configdomain.Pending, format Option[configdomain.OutputFormat]) error {
	machineReadable := format.IsSome()
	repo, err := execute.OpenRepo(execute.OpenRepoArgs{
		CliConfig:        cliConfig,
		IgnoreUnknown:    true,
		PrintBranchNames: !machineReadable,
		PrintCommands:    !machineReadable,
		ValidateGitRepo:  true,
		ValidateIsOnline: false,
	})
	if err != nil {
		if pending {
			return nil
		}
		return err
	}
	data, err := loadDisplayStatusData(repo.RootDir)
	if err != nil {
		return err
	}
	if machineReadable {
		return displayJSONStatus(data, repo.Git, repo.Backend)
	}
	displayStatus(data, pending, repo.Git, repo.Backend)
	if !pending {
		print.Footer(repo.UnvalidatedConfig.NormalConfig.Verbose, repo.CommandsCounter.Immutable(), []string{})
	}
	return nil
}

func loadDisplayStatusData(rootDir gitdomain.RepoRootDir) (displayStatusData, error) {
	userConfigDir, err := cli.SystemUserConfigDir()
	if err != nil {
		return displayStatusData{}, err
	}
	configDirRepo := userConfigDir.RepoConfigDir(rootDir)
	runstatePath := runstate.NewRunstatePath(configDirRepo)
	state, err := runstate.Load(runstatePath)
	if err != nil {
		return displayStatusData{}, err
	}
	return displayStatusData{
		filepath: runstatePath,
		state:    state,
	}, nil
}
