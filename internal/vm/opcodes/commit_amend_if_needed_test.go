package opcodes_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/git-town/git-town/v24/internal/config"
	"github.com/git-town/git-town/v24/internal/test/testruntime"
	"github.com/git-town/git-town/v24/internal/vm/opcodes"
	"github.com/git-town/git-town/v24/internal/vm/shared"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestCommitAmendIfNeeded(t *testing.T) {
	t.Parallel()

	t.Run("clean merge in progress", func(t *testing.T) {
		t.Parallel()
		repo := testruntime.Create(t)
		repo.MustRun("git", "checkout", "-b", "source")
		repo.MustRun("git", "commit", "--allow-empty", "-m", "source")
		repo.MustRun("git", "checkout", "initial")
		repo.MustRun("git", "commit", "--allow-empty", "-m", "original")
		repo.MustRun("git", "merge", "--no-ff", "--no-commit", "source")
		originalTip := repo.MustQuery("git", "rev-parse", "HEAD")
		mergeHead := repo.MustQuery("git", "rev-parse", "MERGE_HEAD")
		must.Eq(t, "", repo.MustQuery("git", "status", "--porcelain"))
		args := shared.RunArgs{ //exhaustruct:ignore
			Backend:  repo,
			Config:   NewMutable(new(config.ValidatedConfig)),
			Frontend: repo,
			Git:      *repo.Git,
		}

		err := (&opcodes.CommitAmendIfNeeded{Branch: "initial"}).Run(args)
		must.ErrorContains(t, err, "cannot amend during a merge")
		must.Eq(t, originalTip, repo.MustQuery("git", "rev-parse", "HEAD"))
		must.Eq(t, mergeHead, repo.MustQuery("git", "rev-parse", "MERGE_HEAD"))
	})

	t.Run("clean working tree", func(t *testing.T) {
		t.Parallel()
		repo := testruntime.Create(t)
		originalTip := repo.MustQuery("git", "rev-parse", "HEAD")
		// An unnecessary amend must change the SHA even if its timestamp matches.
		repo.MustRun("git", "config", "user.name", "other committer")
		args := shared.RunArgs{ //exhaustruct:ignore
			Backend:  repo,
			Config:   NewMutable(new(config.ValidatedConfig)),
			Frontend: repo,
			Git:      *repo.Git,
		}

		must.NoError(t, (&opcodes.CommitAmendIfNeeded{Branch: "initial"}).Run(args))
		must.Eq(t, originalTip, repo.MustQuery("git", "rev-parse", "HEAD"))
		must.Eq(t, "", repo.MustQuery("git", "status", "--porcelain"))
	})

	t.Run("mixed changes", func(t *testing.T) {
		t.Parallel()
		repo := testruntime.Create(t)
		repo.CreateFile("deleted", "old content")
		repo.CreateFile("tracked", "old content")
		repo.MustRun("git", "add", ".")
		originalMessage := "Original subject\n\nOriginal body"
		repo.MustRun("git", "commit", "-m", originalMessage)
		originalParent := repo.MustQuery("git", "rev-parse", "HEAD^")
		originalTip := repo.MustQuery("git", "rev-parse", "HEAD")
		originalCount := repo.MustQuery("git", "rev-list", "--count", "HEAD")

		repo.CreateFile("staged", "staged addition")
		repo.MustRun("git", "add", "staged")
		repo.CreateFile("tracked", "unstaged edit")
		repo.CreateFile("untracked", "unstaged addition")
		must.NoError(t, os.Remove(filepath.Join(repo.WorkingDir, "deleted")))

		args := shared.RunArgs{ //exhaustruct:ignore
			Backend:  repo,
			Config:   NewMutable(new(config.ValidatedConfig)),
			Frontend: repo,
			Git:      *repo.Git,
		}
		must.NoError(t, (&opcodes.CommitAmendIfNeeded{Branch: "initial"}).Run(args))
		must.NotEq(t, originalTip, repo.MustQuery("git", "rev-parse", "HEAD"))
		must.Eq(t, originalParent, repo.MustQuery("git", "rev-parse", "HEAD^"))
		must.Eq(t, originalCount, repo.MustQuery("git", "rev-list", "--count", "HEAD"))
		must.Eq(t, originalMessage, repo.MustQuery("git", "show", "-s", "--format=%B"))
		must.Eq(t, "staged\ntracked\nuntracked", repo.MustQuery("git", "ls-tree", "-r", "--name-only", "HEAD"))
		must.Eq(t, "staged addition", repo.MustQuery("git", "show", "HEAD:staged"))
		must.Eq(t, "unstaged edit", repo.MustQuery("git", "show", "HEAD:tracked"))
		must.Eq(t, "unstaged addition", repo.MustQuery("git", "show", "HEAD:untracked"))
		must.Eq(t, "", repo.MustQuery("git", "status", "--porcelain"))
	})
}
