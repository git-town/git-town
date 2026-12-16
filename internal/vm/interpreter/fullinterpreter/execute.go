package fullinterpreter

import (
	"fmt"
	"os"

	"github.com/git-town/git-town/v24/internal/cli/dialog/dialogcomponents"
	"github.com/git-town/git-town/v24/internal/cli/print"
	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/envconfig"
	"github.com/git-town/git-town/v24/internal/config/systemconfig"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks"
	"github.com/git-town/git-town/v24/internal/gohacks/stringslice"
	"github.com/git-town/git-town/v24/internal/messages"
	"github.com/git-town/git-town/v24/internal/state/runlog"
	"github.com/git-town/git-town/v24/internal/state/runstate"
	"github.com/git-town/git-town/v24/internal/subshell/subshelldomain"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/shared"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

type ExecuteArgs struct {
	Backend                 subshelldomain.RunnerQuerier
	CommandsCounter         Mutable[gohacks.Counter]
	Config                  config.ValidatedConfig
	ConfigDir               configdomain.RepoConfigDir
	Connector               Option[forgedomain.Connector]
	DetectedForgeType       Option[forgedomain.DetectedForgeType]
	DryRun                  configdomain.DryRun
	FinalMessages           stringslice.Collector
	Frontend                subshelldomain.Runner
	Git                     git.Commands
	HasOpenChanges          bool
	InitialBranch           gitdomain.LocalBranchName
	InitialBranchesSnapshot gitdomain.BranchesSnapshot
	InitialConfigSnapshot   configdomain.BeginConfigSnapshot
	InitialStashSize        gitdomain.StashSize
	Inputs                  dialogcomponents.Inputs
	PendingCommand          Option[string]
	RunState                runstate.RunState
}

// Execute runs the commands in the given runstate.
func Execute(args ExecuteArgs) error {
	runlogPath := runlog.NewRunlogPath(args.ConfigDir)
	if err := runlog.Write(runlog.EventStart, args.InitialBranchesSnapshot.Branches, args.PendingCommand, runlogPath); err != nil {
		return err
	}
	enabled := config.DetermineTerminalProgress(envconfig.NewEnvVars(os.Environ()), args.Config.NormalConfig.Interactive, systemconfig.DetermineStdoutTTY())
	progress := print.NewProgress(os.Stdout, enabled)
	progress.Start()
	defer progress.Clear()
	for {
		nextStep, hasNextStep := args.RunState.RunProgram.Pop().Get()
		if !hasNextStep {
			return finished(finishedArgs{
				Backend:         args.Backend,
				CommandsCounter: args.CommandsCounter,
				ConfigDir:       args.ConfigDir,
				DryRun:          args.DryRun,
				FinalMessages:   args.FinalMessages,
				Git:             args.Git,
				Inputs:          args.Inputs,
				RunState:        args.RunState,
				Verbose:         args.Config.NormalConfig.Verbose,
			})
		}
		if _, ok := nextStep.(*opcodes.ExitToShell); ok {
			progress.StepFinished(len(args.RunState.RunProgram))
			return exitToShell(args)
		}
		runnable, isRunnable := nextStep.(shared.Runnable)
		if !isRunnable {
			name := gohacks.TypeName(nextStep)
			if name == "ProgramEndOfBranch" {
				progress.StepFinished(len(args.RunState.RunProgram))
				continue
			}
			panic(fmt.Errorf(messages.OpcodeNotRunnable, gohacks.TypeName(nextStep)))
		}
		err := runnable.Run(shared.RunArgs{
			Backend:                         args.Backend,
			BranchInfos:                     args.InitialBranchesSnapshot.Branches,
			Config:                          NewMutable(&args.Config),
			Connector:                       args.Connector,
			DetectedForgeType:               args.DetectedForgeType,
			FinalMessages:                   args.FinalMessages,
			Frontend:                        args.Frontend,
			Git:                             args.Git,
			Inputs:                          args.Inputs,
			PrependOpcodes:                  args.RunState.RunProgram.Prepend,
			RegisterUndoablePerennialCommit: args.RunState.RegisterUndoablePerennialCommit,
			UpdateInitialSnapshotLocalSHA:   args.InitialBranchesSnapshot.Branches.UpdateLocalSHA,
		})
		if err != nil {
			return errored(nextStep, err, args)
		}
		progress.StepFinished(len(args.RunState.RunProgram))
		if undoExternal, canUndoExternal := nextStep.(shared.ExternalEffects); canUndoExternal {
			args.RunState.UndoAPIProgram = append(args.RunState.UndoAPIProgram, undoExternal.UndoExternalChanges()...)
		}
	}
}
