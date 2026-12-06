package git_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/config/gitconfig"
	"github.com/git-town/git-town/v24/internal/git"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	"github.com/git-town/git-town/v24/internal/gohacks"
	"github.com/git-town/git-town/v24/internal/gohacks/cache"
	"github.com/git-town/git-town/v24/internal/gohacks/stringslice"
	"github.com/git-town/git-town/v24/internal/subshell"
	"github.com/git-town/git-town/v24/internal/test/commands"
	"github.com/git-town/git-town/v24/internal/test/testgit"
	"github.com/git-town/git-town/v24/internal/test/testruntime"
	"github.com/git-town/git-town/v24/pkg/asserts"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestBackendCommands(t *testing.T) {
	t.Parallel()
	initial := gitdomain.LocalBranchName("initial")

	t.Run("BranchAuthors", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		branch := gitdomain.LocalBranchName("branch")
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch,
			FileContent: "file1",
			FileName:    "file1",
			Message:     "first commit",
		})
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch,
			FileContent: "file2",
			FileName:    "file2",
			Message:     "second commit",
		})
		authors := asserts.NoError1(runtime.Git.BranchAuthors(runtime.TestRunner, branch, initial))
		must.Eq(t, []gitdomain.Author{"user <email@example.com>"}, authors)
	})

	t.Run("BranchContainsMerges", func(t *testing.T) {
		t.Parallel()
		t.Run("branch has a merge commit", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch1 := gitdomain.LocalBranchName("branch-1")
			branch2 := gitdomain.LocalBranchName("branch-2")
			asserts.NoError(runtime.Git.CreateAndCheckoutBranch(runtime, branch1))
			runtime.CreateBranch(branch2, branch1.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch1,
				FileContent: "content",
				FileName:    "file1",
				Message:     "commit 1",
			})
			runtime.CheckoutBranch(branch2)
			asserts.NoError(runtime.Git.MergeNoFastForward(runtime, configdomain.UseDefaultMessage(), branch1))
			have := asserts.NoError1(runtime.Git.BranchContainsMerges(runtime, branch2, branch1))
			must.True(t, have)
		})
		t.Run("branch has no merge commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch1 := gitdomain.LocalBranchName("branch-1")
			asserts.NoError(runtime.Git.CreateAndCheckoutBranch(runtime, branch1))
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch1,
				FileContent: "content",
				FileName:    "file1",
				Message:     "commit 1",
			})
			have := asserts.NoError1(runtime.Git.BranchContainsMerges(runtime, branch1, initial))
			must.False(t, have)
		})
	})

	t.Run("BranchContentInParent", func(t *testing.T) {
		t.Parallel()
		t.Run("branch without commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("branch changes are not in the parent", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch changes were squash-merged into the parent", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "branch commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 2",
				FileName:    "file2",
				Message:     "branch commit 2",
			})
			runtime.CheckoutBranch(initial)
			err := runtime.Git.SquashMerge(runtime, branch)
			must.NoError(t, err)
			runtime.MustRun("git", "commit", "-m", "squashed branch")
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("parent contains the branch changes plus unrelated changes in other files", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "squashed branch",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "other content",
				FileName:    "file2",
				Message:     "unrelated parent commit",
			})
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("parent changed a file of the branch further after the squash-merge", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "squashed branch",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "newer content",
				FileName:    "file1",
				Message:     "further parent commit",
			})
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("parent contains only some of the branch changes", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "branch commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 2",
				FileName:    "file2",
				Message:     "branch commit 2",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "partial squash",
			})
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch deletes a file", func(t *testing.T) {
			t.Parallel()
			t.Run("parent also deleted the file", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content",
					FileName:    "file1",
					Message:     "add file",
				})
				branch := gitdomain.LocalBranchName("branch")
				runtime.CreateBranch(branch, initial.BranchName())
				runtime.CheckoutBranch(branch)
				runtime.MustRun("git", "rm", "file1")
				runtime.MustRun("git", "commit", "-m", "delete file on branch")
				runtime.CheckoutBranch(initial)
				runtime.MustRun("git", "rm", "file1")
				runtime.MustRun("git", "commit", "-m", "delete file on parent")
				have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
				must.True(t, have)
			})
			t.Run("parent still has the file", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content",
					FileName:    "file1",
					Message:     "add file",
				})
				branch := gitdomain.LocalBranchName("branch")
				runtime.CreateBranch(branch, initial.BranchName())
				runtime.CheckoutBranch(branch)
				runtime.MustRun("git", "rm", "file1")
				runtime.MustRun("git", "commit", "-m", "delete file on branch")
				have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
				must.False(t, have)
			})
		})
		t.Run("branch with same name as folder", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "content 1",
				FileName:    "test/file1",
				Message:     "commit 1",
			})
			branch := gitdomain.LocalBranchName("test")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "content 2",
				FileName:    "file2",
				Message:     "commit 2",
			})
			have := asserts.NoError1(runtime.Git.BranchContentInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("parent branch does not exist", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			_, err := runtime.Git.BranchContentInParent(runtime.TestRunner, branch, "zonk")
			must.Error(t, err)
		})
	})

	t.Run("BranchExists", func(t *testing.T) {
		t.Parallel()
		origin := testruntime.Create(t)
		repoDir := t.TempDir()
		runner := testruntime.Clone(origin.TestRunner, repoDir)
		runner.CreateBranch("b1", initial.BranchName())
		runner.CreateBranch("b2", initial.BranchName())
		must.True(t, runner.Git.BranchExists(runner, "b1"))
		must.True(t, runner.Git.BranchExists(runner, "b2"))
		must.False(t, runner.Git.BranchExists(runner, "b3"))
	})

	t.Run("BranchHasUnmergedChanges", func(t *testing.T) {
		t.Parallel()
		t.Run("branch without commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			have := asserts.NoError1(runtime.Git.BranchHasUnmergedChanges(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch with commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "original content",
				FileName:    "file1",
				Message:     "commit 1",
			})
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "modified content",
				FileName:    "file1",
				Message:     "commit 2",
			})
			have := asserts.NoError1(runtime.Git.BranchHasUnmergedChanges(runtime.TestRunner, branch, initial))
			must.True(t, have)
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "original content",
				FileName:    "file1",
				Message:     "commit 3",
			})
			have = asserts.NoError1(runtime.Git.BranchHasUnmergedChanges(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch with same name as folder", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "content 1",
				FileName:    "test/file1",
				Message:     "commit 1",
			})
			branch := gitdomain.LocalBranchName("test")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "content 2",
				FileName:    "file2",
				Message:     "commit 2",
			})
			have := asserts.NoError1(runtime.Git.BranchHasUnmergedChanges(runtime.TestRunner, branch, initial))
			must.True(t, have, must.Sprint("branch with commits that make changes"))
		})
	})

	t.Run("BranchInSyncWithParent", func(t *testing.T) {
		t.Parallel()
		t.Run("child has the same commits as parent", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "content",
				FileName:    "parent_file",
				Message:     "add parent file",
			})
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.True(t, inSync)
		})
		t.Run("parent has extra commit", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "content",
				FileName:    "file",
				Message:     "commit on both parent and child",
			})
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "content 2",
				FileName:    "file",
				Message:     "commit only on parent",
			})
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.False(t, inSync)
		})
		t.Run("child has extra commit", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "content",
				FileName:    "file",
				Message:     "commit on both parent and child",
			})
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			local.CreateCommit(testgit.Commit{
				Branch:      "child",
				FileContent: "content 2",
				FileName:    "file",
				Message:     "commit only on child",
			})
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.True(t, inSync)
		})
		t.Run("empty parent", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			local.CreateCommit(testgit.Commit{
				Branch:      "child",
				FileContent: "content 2",
				FileName:    "file",
				Message:     "commit only on child",
			})
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.True(t, inSync)
		})
		t.Run("both empty", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.True(t, inSync)
		})
		t.Run("child amends a commit from the parent", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			must.NoError(t, local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "parent content",
				FileName:    "file",
				Message:     "parent adds file",
			})
			must.NoError(t, local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			local.CreateFile("file", "child content")
			local.StageFiles("file")
			local.AmendCommit()
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.False(t, inSync)
		})
		t.Run("parent amends a commit", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			must.NoError(t, local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "parent content",
				FileName:    "file",
				Message:     "parent adds file",
			})
			must.NoError(t, local.Git.CreateBranch(local.TestRunner, "child", "parent"))
			local.CreateFile("file", "amended content")
			local.StageFiles("file")
			local.AmendCommit()
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.False(t, inSync)
		})
		t.Run("parent gets rebased", func(t *testing.T) {
			t.Parallel()
			local := testruntime.Create(t)
			must.NoError(t, local.Git.CreateAndCheckoutBranch(local.TestRunner, "parent"))
			local.CreateCommit(testgit.Commit{
				Branch:      "parent",
				FileContent: "parent content",
				FileName:    "parent_file",
				Message:     "parent commit",
			})
			must.NoError(t, local.Git.CreateAndCheckoutBranch(local.TestRunner, "child"))
			local.CreateCommit(testgit.Commit{
				Branch:      "initial",
				FileContent: "initial content",
				FileName:    "initial_file",
				Message:     "initial commit",
			})
			local.CheckoutBranch("parent")
			asserts.NoError(local.RebaseAgainstBranch("initial"))
			inSync := asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "parent", "initial"))
			must.True(t, inSync)
			local.CheckoutBranch("child")
			inSync = asserts.NoError1(local.Git.BranchInSyncWithParent(local.TestRunner, "child", "parent"))
			must.False(t, inSync)
		})
	})

	t.Run("BranchInSyncWithTracking", func(t *testing.T) {
		t.Parallel()
		t.Run("branch has no commits", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "branch"))
			asserts.NoError(local.Git.CreateTrackingBranch(local.TestRunner, "branch", gitdomain.RemoteOrigin, false))
			inSync := asserts.NoError1(local.Git.BranchInSyncWithTracking(local.TestRunner, "branch", "origin/branch"))
			must.True(t, inSync)
		})
		t.Run("branch has local commits", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "branch"))
			asserts.NoError(local.Git.CreateTrackingBranch(local.TestRunner, "branch", gitdomain.RemoteOrigin, false))
			local.CreateCommit(testgit.Commit{
				Branch:      "branch",
				FileContent: "content",
				FileName:    "local_file",
				Message:     "add local file",
			})
			inSync := asserts.NoError1(local.Git.BranchInSyncWithTracking(local.TestRunner, "branch", "origin/branch"))
			must.False(t, inSync)
		})
		t.Run("branch has remote commits", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "branch"))
			asserts.NoError(local.Git.CreateTrackingBranch(local.TestRunner, "branch", gitdomain.RemoteOrigin, false))
			origin.CreateCommit(testgit.Commit{
				Branch:      "branch",
				FileContent: "content",
				FileName:    "remote_file",
				Message:     "add remote file",
			})
			local.Fetch()
			inSync := asserts.NoError1(local.Git.BranchInSyncWithTracking(local.TestRunner, "branch", "origin/branch"))
			must.False(t, inSync)
		})
		t.Run("branch has different local and remote commits", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			asserts.NoError(local.Git.CreateAndCheckoutBranch(local.TestRunner, "branch"))
			asserts.NoError(local.Git.CreateTrackingBranch(local.TestRunner, "branch", gitdomain.RemoteOrigin, false))
			local.CreateCommit(testgit.Commit{
				Branch:      "branch",
				FileContent: "content",
				FileName:    "local_file",
				Message:     "add local file",
			})
			origin.CreateCommit(testgit.Commit{
				Branch:      "branch",
				FileContent: "content",
				FileName:    "remote_file",
				Message:     "add remote file",
			})
			local.Fetch()
			inSync := asserts.NoError1(local.Git.BranchInSyncWithTracking(local.TestRunner, "branch", "origin/branch"))
			must.False(t, inSync)
		})
	})

	t.Run("BranchSquashAppliedInParent", func(t *testing.T) {
		t.Parallel()
		t.Run("branch without commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch changes are not in the parent", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch with one commit that was squash-merged into the parent", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			runtime.CheckoutBranch(initial)
			err := runtime.Git.SquashMerge(runtime, branch)
			must.NoError(t, err)
			runtime.MustRun("git", "commit", "--message=squash-commit")
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("branch with multiple commits that were squash-merged into the parent", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "branch commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 2",
				FileName:    "file2",
				Message:     "branch commit 2",
			})
			runtime.CheckoutBranch(initial)
			err := runtime.Git.SquashMerge(runtime, branch)
			must.NoError(t, err)
			runtime.MustRun("git", "commit", "--message=squash-commit")
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("branch commits modify the same file multiple times and were squash-merged into the parent", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "branch commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 2",
				FileName:    "file1",
				Message:     "branch commit 2",
			})
			runtime.CheckoutBranch(initial)
			err := runtime.Git.SquashMerge(runtime, branch)
			must.NoError(t, err)
			runtime.MustRun("git", "commit", "--message=squash-commit")
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("parent received unrelated commits before the squash-merge", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "other content",
				FileName:    "file2",
				Message:     "unrelated parent commit",
			})
			runtime.CheckoutBranch(initial)
			err := runtime.Git.SquashMerge(runtime, branch)
			must.NoError(t, err)
			runtime.MustRun("git", "commit", "--message=squash-commit")
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("parent changed a file of the branch after the squash-merge via separate commit", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			runtime.CheckoutBranch(initial)
			err := runtime.Git.SquashMerge(runtime, branch)
			must.NoError(t, err)
			runtime.MustRun("git", "commit", "--message=squash-commit")
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "newer content",
				FileName:    "file1",
				Message:     "further parent commit",
			})
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.True(t, have)
		})
		t.Run("parent contains only some of the branch changes", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "branch commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 2",
				FileName:    "file2",
				Message:     "branch commit 2",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "partial squash",
			})
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("parent contains the branch changes split across multiple commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 1",
				FileName:    "file1",
				Message:     "branch commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content 2",
				FileName:    "file2",
				Message:     "branch commit 2",
			})
			runtime.CheckoutBranch(initial)
			runtime.MustRun("git", "cherry-pick", branch.String()+"~1", branch.String())
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("parent contains a squash-merge with different content", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch,
				FileContent: "branch content",
				FileName:    "file1",
				Message:     "branch commit",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "different content",
				FileName:    "file1",
				Message:     "squashed branch",
			})
			have := asserts.NoError1(runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, initial))
			must.False(t, have)
		})
		t.Run("branch does not exist", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			_, err := runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, "zonk", initial)
			must.Error(t, err)
		})
		t.Run("parent branch does not exist", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch")
			runtime.CreateBranch(branch, initial.BranchName())
			_, err := runtime.Git.BranchSquashAppliedInParent(runtime.TestRunner, branch, "zonk")
			must.Error(t, err)
		})
	})

	t.Run("BranchesAvailableInCurrentWorktree", func(t *testing.T) {
		t.Parallel()
		t.Run("includes branches not checked out anywhere", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateBranch("branch1", initial.BranchName())
			runtime.CreateBranch("branch2", initial.BranchName())
			runtime.CheckoutBranch("branch1")
			available := asserts.NoError1(runtime.Git.BranchesAvailableInCurrentWorktree(runtime))
			must.SliceContainsAll(t, gitdomain.LocalBranchNames{
				gitdomain.LocalBranchName("initial"),
				gitdomain.LocalBranchName("branch1"),
				gitdomain.LocalBranchName("branch2"),
			}, available)
		})

		t.Run("excludes branch checked out in another worktree", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateBranch("branch1", initial.BranchName())
			runtime.CreateBranch("branch2", initial.BranchName())
			worktreeDir := t.TempDir()
			runtime.AddWorktree(worktreeDir, "branch1")
			available := asserts.NoError1(runtime.Git.BranchesAvailableInCurrentWorktree(runtime))
			must.SliceContainsAll(t, gitdomain.LocalBranchNames{
				gitdomain.LocalBranchName("initial"),
				gitdomain.LocalBranchName("branch2"),
			}, available)
		})

		t.Run("excludes remote branches", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			origin.CreateBranch("remote-branch", initial.BranchName())
			local.Fetch()
			available := asserts.NoError1(local.Git.BranchesAvailableInCurrentWorktree(local))
			must.SliceContainsAll(t, gitdomain.LocalBranchNames{
				gitdomain.LocalBranchName("initial"),
			}, available)
		})

		t.Run("empty repository", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			available := asserts.NoError1(runtime.Git.BranchesAvailableInCurrentWorktree(runtime))
			must.SliceContainsAll(t, gitdomain.LocalBranchNames{
				gitdomain.LocalBranchName("initial"),
			}, available)
		})

		t.Run("includes branch that is HEAD of a bare worktree", func(t *testing.T) {
			t.Parallel()
			// Create a bare clone; its HEAD points to "initial".
			// Add a linked worktree for a new branch.
			// From the linked worktree, "initial" must still appear as available
			// because it is only associated with a bare repo, not truly checked out.
			origin := testruntime.Create(t)
			bareDir := t.TempDir()
			origin.MustRun("git", "clone", "--bare", origin.WorkingDir, bareDir)
			worktreeDir := t.TempDir()
			origin.MustRun("git", "-C", bareDir, "worktree", "add", "-b", "feature", worktreeDir)
			linked := testruntime.New(worktreeDir, origin.HomeDir, origin.BinDir)
			available := asserts.NoError1(linked.Git.BranchesAvailableInCurrentWorktree(linked))
			must.Eq(t, gitdomain.LocalBranchNames{
				gitdomain.LocalBranchName("feature"), // current branch in linked worktree
				gitdomain.LocalBranchName("initial"), // bare HEAD — must be available
			}, available)
		})
	})

	t.Run("BranchesSnapshot", func(t *testing.T) {
		t.Parallel()
		t.Run("recognizes the active branch names", func(t *testing.T) {
			t.Parallel()
			t.Run("first branch is checked out", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateBranch("first-branch", initial.BranchName())
				runtime.CreateBranch("second-branch", initial.BranchName())
				runtime.CheckoutBranch("first-branch")
				snapshot := asserts.NoError1(runtime.Git.BranchesSnapshot(runtime))
				must.True(t, snapshot.Active.EqualSome("first-branch"))
			})

			t.Run("second branch is checked out", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateBranch("first-branch", initial.BranchName())
				runtime.CreateBranch("second-branch", initial.BranchName())
				runtime.CheckoutBranch("second-branch")
				snapshot := asserts.NoError1(runtime.Git.BranchesSnapshot(runtime))
				must.True(t, snapshot.Active.EqualSome("second-branch"))
			})

			t.Run("in the middle of a rebase", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateBranch("branch", initial.BranchName())
				runtime.CreateCommit(testgit.Commit{
					Branch:      "branch",
					FileContent: "branch content",
					FileName:    "file",
					Message:     "branch commit",
				})
				runtime.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "initial content",
					FileName:    "file",
					Message:     "initial commit",
				})
				runtime.CheckoutBranch("branch")
				err := runtime.RebaseAgainstBranch(initial)
				must.Error(t, err)
				rebaseInProgress := asserts.NoError1(runtime.Git.HasRebaseInProgress(runtime))
				must.True(t, rebaseInProgress)
				snapshot := asserts.NoError1(runtime.Git.BranchesSnapshot(runtime))
				must.Eq(t, None[gitdomain.LocalBranchName](), snapshot.Active)
			})
		})

		t.Run("recognizes the branch sync status", func(t *testing.T) {
			t.Parallel()
			t.Run("branch is ahead of its remote branch", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				origin.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content",
					FileName:    "file",
					Message:     "local and origin commit",
				})
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				local.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content 2",
					FileName:    "file",
					Message:     "local commit",
				})
				commits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: Some(initial),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: commits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusAhead,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(commits[1].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("branch is behind its remote branch", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				origin.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content",
					FileName:    "file",
					Message:     "local and origin commit",
				})
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				origin.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content 2",
					FileName:    "file",
					Message:     "origin commit",
				})
				local.Fetch()
				commits := asserts.NoError1(origin.Git.CommitsInBranch(origin, initial, None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: Some(initial),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: commits[1].SHA}),
							SyncStatus: gitdomain.SyncStatusBehind,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(commits[0].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("branch is ahead and behind its remote branch", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				origin.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content",
					FileName:    "file",
					Message:     "local and origin commit",
				})
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				local.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content 2",
					FileName:    "file",
					Message:     "local commit",
				})
				origin.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content 3",
					FileName:    "file",
					Message:     "origin commit",
				})
				local.Fetch()
				originCommits := asserts.NoError1(origin.Git.CommitsInBranch(origin, initial, None[gitdomain.LocalBranchName]()))
				localCommits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: Some(initial),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: localCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusNotInSync,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(originCommits[0].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("branch is in sync", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				origin.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content",
					FileName:    "file",
					Message:     "local and origin commit",
				})
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				commits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: Some(initial),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: commits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusUpToDate,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(commits[0].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("remote-only branch", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				origin.CreateAndCheckoutFeatureBranch("branch", initial)
				origin.CreateCommit(testgit.Commit{
					Branch:      "branch",
					FileContent: "content",
					FileName:    "file",
					Message:     "origin commit",
				})
				localCommits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
				local.Fetch()
				originBranchCommits := asserts.NoError1(origin.Git.CommitsInBranch(origin, "branch", Some(initial)))
				want := gitdomain.BranchesSnapshot{
					Active: Some(initial),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: localCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusUpToDate,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(localCommits[0].SHA),
						},
						gitdomain.BranchInfo{
							Local:      None[gitdomain.BranchData](),
							SyncStatus: gitdomain.SyncStatusRemoteOnly,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/branch")),
							RemoteSHA:  Some(originBranchCommits[0].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("local-only branch", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				initialCommits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
				local.CreateAndCheckoutFeatureBranch("branch", initial)
				local.CreateCommit(testgit.Commit{
					Branch:      "branch",
					FileContent: "content",
					FileName:    "file",
					Message:     "local commit",
				})
				localBranchCommits := asserts.NoError1(local.Git.CommitsInBranch(local, "branch", Some(initial)))
				want := gitdomain.BranchesSnapshot{
					Active: Some[gitdomain.LocalBranchName]("branch"),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: "branch", SHA: localBranchCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusLocalOnly,
							RemoteName: None[gitdomain.RemoteBranchName](),
							RemoteSHA:  None[gitdomain.SHA](),
						},
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: initialCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusUpToDate,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(initialCommits[0].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("branch is deleted at the remote", func(t *testing.T) {
				t.Parallel()
				origin := testruntime.Create(t)
				local := testruntime.Clone(origin.TestRunner, t.TempDir())
				origin.CreateAndCheckoutFeatureBranch("branch", initial)
				origin.CreateCommit(testgit.Commit{
					Branch:      "branch",
					FileContent: "content",
					FileName:    "file",
					Message:     "origin commit",
				})
				local.Fetch()
				local.CheckoutBranch("branch")
				origin.CheckoutBranch(initial)
				asserts.NoError(origin.Git.DeleteLocalBranch(origin, "branch"))
				local.Fetch()
				initialCommits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
				branchCommits := asserts.NoError1(local.Git.CommitsInBranch(local, "branch", None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: Some[gitdomain.LocalBranchName]("branch"),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: "branch", SHA: branchCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusDeletedAtRemote,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/branch")),
							RemoteSHA:  None[gitdomain.SHA](),
						},
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: initialCommits[1].SHA}),
							SyncStatus: gitdomain.SyncStatusUpToDate,
							RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
							RemoteSHA:  Some(initialCommits[1].SHA),
						},
					},
				}
				have := asserts.NoError1(local.Git.BranchesSnapshot(local))
				must.Eq(t, want, have)
			})

			t.Run("branch is active in another worktree", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateBranch("branch", initial.BranchName())
				worktreeDir := t.TempDir()
				runtime.AddWorktree(worktreeDir, "branch")
				commits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime, initial, None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: Some[gitdomain.LocalBranchName]("initial"),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: "branch", SHA: commits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusOtherWorktree,
							RemoteName: None[gitdomain.RemoteBranchName](),
							RemoteSHA:  None[gitdomain.SHA](),
						},
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: commits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusLocalOnly,
							RemoteName: None[gitdomain.RemoteBranchName](),
							RemoteSHA:  None[gitdomain.SHA](),
						},
					},
				}
				have := asserts.NoError1(runtime.Git.BranchesSnapshot(runtime))
				must.Eq(t, want, have)
			})

			t.Run("branch is HEAD of a bare worktree", func(t *testing.T) {
				t.Parallel()
				// When working in a linked worktree from a bare repo, the branch that
				// the bare repo's HEAD points to must NOT get SyncStatusOtherWorktree.
				origin := testruntime.Create(t)
				bareDir := t.TempDir()
				origin.MustRun("git", "clone", "--bare", origin.WorkingDir, bareDir)
				worktreeDir := t.TempDir()
				origin.MustRun("git", "-C", bareDir, "worktree", "add", "-b", "feature", worktreeDir)
				linked := testruntime.New(worktreeDir, origin.HomeDir, origin.BinDir)
				snapshot := asserts.NoError1(linked.Git.BranchesSnapshot(linked))
				for _, branchInfo := range snapshot.Branches {
					localData, hasLocal := branchInfo.Local.Get()
					if hasLocal && localData.Name == initial {
						must.NotEq(t, gitdomain.SyncStatusOtherWorktree, branchInfo.SyncStatus)
						return
					}
				}
				t.Fatal("branch 'initial' not found in snapshot")
			})

			t.Run("in the middle of a rebase", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateBranch("branch", "initial")
				runtime.CreateCommit(testgit.Commit{
					Branch:      "branch",
					FileContent: "branch content",
					FileName:    "file",
					Message:     "branch commit",
				})
				runtime.CreateCommit(testgit.Commit{
					Branch:      "initial",
					FileContent: "initial content",
					FileName:    "file",
					Message:     "initial commit",
				})
				runtime.CheckoutBranch("branch")
				err := runtime.RebaseAgainstBranch("initial")
				must.Error(t, err)
				rebaseInProgress := asserts.NoError1(runtime.Git.HasRebaseInProgress(runtime))
				must.True(t, rebaseInProgress)
				branchCommits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime, "branch", Some(initial)))
				initialCommits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime, initial, None[gitdomain.LocalBranchName]()))
				want := gitdomain.BranchesSnapshot{
					Active: None[gitdomain.LocalBranchName](),
					Branches: gitdomain.BranchInfos{
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: "branch", SHA: branchCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusLocalOnly,
							RemoteName: None[gitdomain.RemoteBranchName](),
							RemoteSHA:  None[gitdomain.SHA](),
						},
						gitdomain.BranchInfo{
							Local:      Some(gitdomain.BranchData{Name: initial, SHA: initialCommits[0].SHA}),
							SyncStatus: gitdomain.SyncStatusLocalOnly,
							RemoteName: None[gitdomain.RemoteBranchName](),
							RemoteSHA:  None[gitdomain.SHA](),
						},
					},
				}
				have := asserts.NoError1(runtime.Git.BranchesSnapshot(runtime))
				must.Eq(t, want, have)
			})
		})

		t.Run("square brackets in the commit message", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			local.CreateBranch("branch-1", initial.BranchName())
			local.CreateCommit(testgit.Commit{
				Branch:      "branch-1",
				FileContent: "content",
				FileName:    "file",
				Message:     "[ci skip] local commit",
			})
			local.CreateBranch("branch-2", initial.BranchName()) // Both local and remote
			local.CreateCommit(testgit.Commit{
				Branch:      "branch-2",
				FileContent: "content",
				FileName:    "file",
				Message:     "[ci skip] local and origin commit",
			})
			local.PushBranchToRemote(gitdomain.LocalBranchName("branch-2"), gitdomain.RemoteOrigin)
			origin.CreateBranch("branch-3", initial.BranchName()) // Remote only
			origin.CreateCommit(testgit.Commit{
				Branch:      "branch-3",
				FileContent: "content",
				FileName:    "file",
				Message:     "[ci skip] origin commit",
			})
			local.Fetch()
			branch1Commits := asserts.NoError1(local.Git.CommitsInBranch(local, "branch-1", Some(initial)))
			branch2Commits := asserts.NoError1(local.Git.CommitsInBranch(local, "branch-2", Some(initial)))
			initialCommits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
			branch3Commits := asserts.NoError1(local.Git.CommitsInBranch(local, "origin/branch-3", gitdomain.LocalBranchNameOpt("origin/initial")))
			want := gitdomain.BranchesSnapshot{
				Active: gitdomain.LocalBranchNameOpt("branch-2"),
				Branches: gitdomain.BranchInfos{
					gitdomain.BranchInfo{
						Local:      Some(gitdomain.BranchData{Name: "branch-1", SHA: branch1Commits[0].SHA}),
						SyncStatus: gitdomain.SyncStatusLocalOnly,
						RemoteName: None[gitdomain.RemoteBranchName](),
						RemoteSHA:  None[gitdomain.SHA](),
					},
					gitdomain.BranchInfo{
						Local:      Some(gitdomain.BranchData{Name: "branch-2", SHA: branch2Commits[0].SHA}),
						SyncStatus: gitdomain.SyncStatusUpToDate,
						RemoteName: Some(gitdomain.RemoteBranchName("origin/branch-2")),
						RemoteSHA:  Some(branch2Commits[0].SHA),
					},
					gitdomain.BranchInfo{
						Local:      Some(gitdomain.BranchData{Name: initial, SHA: initialCommits[1].SHA}),
						SyncStatus: gitdomain.SyncStatusUpToDate,
						RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
						RemoteSHA:  Some(initialCommits[1].SHA),
					},
					gitdomain.BranchInfo{
						Local:      None[gitdomain.BranchData](),
						SyncStatus: gitdomain.SyncStatusRemoteOnly,
						RemoteName: Some(gitdomain.RemoteBranchName("origin/branch-3")),
						RemoteSHA:  Some(branch3Commits[0].SHA),
					},
				},
			}
			have := asserts.NoError1(local.Git.BranchesSnapshot(local))
			must.Eq(t, want, have)
		})

		t.Run("ignores symbolic refs", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.Create(t)
			local := testruntime.Clone(origin.TestRunner, t.TempDir())
			asserts.NoError(local.Run("git", "symbolic-ref", "refs/remotes/origin/master", "refs/remotes/origin/initial"))
			commits := asserts.NoError1(local.Git.CommitsInBranch(local, initial, None[gitdomain.LocalBranchName]()))
			want := gitdomain.BranchesSnapshot{
				Active: Some(initial),
				Branches: gitdomain.BranchInfos{
					gitdomain.BranchInfo{
						Local:      Some(gitdomain.BranchData{Name: initial, SHA: commits[0].SHA}),
						SyncStatus: gitdomain.SyncStatusUpToDate,
						RemoteName: Some(gitdomain.RemoteBranchName("origin/initial")),
						RemoteSHA:  Some(commits[0].SHA),
					},
				},
			}
			have := asserts.NoError1(local.Git.BranchesSnapshot(local))
			must.Eq(t, want, have)
		})
	})

	t.Run("CheckoutBranch", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		branch := gitdomain.LocalBranchName("branch1")
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CheckoutBranch(branch)
		currentBranch := asserts.NoError1(runtime.Git.CurrentBranch(runtime.TestRunner)).GetOrPanic()
		must.EqOp(t, branch, currentBranch)
		runtime.CheckoutBranch(initial)
		currentBranch = asserts.NoError1(runtime.Git.CurrentBranch(runtime.TestRunner)).GetOrPanic()
		must.EqOp(t, initial, currentBranch)
	})

	t.Run("CommentOutSquashCommitMessage", func(t *testing.T) {
		t.Parallel()
		t.Run("comments out the squash message in a normal repo", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			gitDir := runtime.MustQueryTrim("git", "rev-parse", "--absolute-git-dir").String()
			squashMessageFile := filepath.Join(gitDir, "SQUASH_MSG")
			asserts.NoError(os.WriteFile(squashMessageFile, []byte("line 1\nline 2\n"), 0o600))
			asserts.NoError(runtime.Git.CommentOutSquashCommitMessage(runtime, None[string]()))
			have := string(asserts.NoError1(os.ReadFile(squashMessageFile)))
			must.EqOp(t, "# line 1\n# line 2\n# ", have)
		})
		t.Run("resolves SQUASH_MSG relative to the per-worktree git dir in a linked worktree", func(t *testing.T) {
			t.Parallel()
			// In a linked worktree, ".git" is a file pointing at the real git dir,
			// so the literal path ".git/SQUASH_MSG" would fail with "not a directory".
			origin := testruntime.Create(t)
			worktreeDir := t.TempDir()
			origin.MustRun("git", "worktree", "add", "-b", "feature", worktreeDir)
			linked := testruntime.New(worktreeDir, origin.HomeDir, origin.BinDir)
			gitDir := linked.MustQueryTrim("git", "rev-parse", "--absolute-git-dir").String()
			squashMessageFile := filepath.Join(gitDir, "SQUASH_MSG")
			asserts.NoError(os.WriteFile(squashMessageFile, []byte("body\n"), 0o600))
			asserts.NoError(linked.Git.CommentOutSquashCommitMessage(linked, Some("prefix")))
			have := string(asserts.NoError1(os.ReadFile(squashMessageFile)))
			must.EqOp(t, "# prefix\n# body\n# ", have)
		})
	})

	t.Run("CommitSHAsInFeatureBranchWithoutMerges orders ancestor SHAs before descendant SHAs", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		branch := gitdomain.LocalBranchName("branch1")
		side := gitdomain.LocalBranchName("side")
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CheckoutBranch(branch)
		commitWithDate := func(fileName, message, date string) {
			runtime.CreateFile(fileName, message)
			runtime.MustRun("git", "add", fileName)
			env := append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
			asserts.NoError(runtime.RunWithEnv(env, "git", "commit", "-m", message))
		}
		commitWithDate("ancestor_file", "ancestor", "2024-01-02 00:00:00 +0000")
		runtime.CreateBranch(side, branch.BranchName())
		commitWithDate("child_1_file", "child 1", "2024-01-03 00:00:00 +0000")
		runtime.CheckoutBranch(side)
		commitWithDate("child_2_file", "child 2", "2024-01-01 00:00:00 +0000")
		runtime.CheckoutBranch(branch)
		runtime.MustRun("git", "merge", "--no-edit", side.String())
		commitSHAs := asserts.NoError1(runtime.Git.CommitSHAsInFeatureBranchWithoutMerges(runtime.TestRunner, branch, gitdomain.BranchNameOrPanic("initial")))
		must.EqOp(t, 3, len(commitSHAs))
		commitMessages := make(gitdomain.CommitMessages, len(commitSHAs))
		for c, sha := range commitSHAs {
			commitMessages[c] = asserts.NoError1(runtime.Git.CommitMessageVerbatim(runtime.TestRunner, sha))
		}
		joinedMessage := commitMessages.Join().String()
		ancestorIndex := strings.Index(joinedMessage, "ancestor")
		child1Index := strings.Index(joinedMessage, "child 1")
		child2Index := strings.Index(joinedMessage, "child 2")
		must.True(t, ancestorIndex >= 0)
		must.True(t, child1Index >= 0)
		must.True(t, child2Index >= 0)
		must.True(t, ancestorIndex < child1Index)
		must.True(t, ancestorIndex < child2Index)
	})

	t.Run("CommitsInBranch", func(t *testing.T) {
		t.Parallel()
		t.Run("feature branch contains commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch1")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file1",
				Message:  "commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file2",
				Message:  "commit 2",
			})
			commits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime.TestRunner, branch, gitdomain.LocalBranchNameOpt("initial")))
			haveMessages := commits.Messages()
			wantMessages := gitdomain.NewCommitMessages("commit 1", "commit 2")
			must.Eq(t, wantMessages, haveMessages)
		})
		t.Run("feature branch contains no commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch1")
			runtime.CreateBranch(branch, initial.BranchName())
			commits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime, branch, gitdomain.LocalBranchNameOpt("initial")))
			must.EqOp(t, 0, len(commits))
		})
		t.Run("main branch contains commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:   initial,
				FileName: "file1",
				Message:  "commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:   initial,
				FileName: "file2",
				Message:  "commit 2",
			})
			commits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime, initial, None[gitdomain.LocalBranchName]()))
			must.EqOp(t, 3, len(commits)) // 1 initial commit + 2 test commits
		})
		t.Run("main branch contains no commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			commits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime, initial, None[gitdomain.LocalBranchName]()))
			must.EqOp(t, 1, len(commits)) // the initial commit
		})
	})

	t.Run("CommitsInFeatureBranch", func(t *testing.T) {
		t.Parallel()
		t.Run("feature branch contains commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch1")
			runtime.CreateBranch(branch, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file1",
				Message:  "commit 1\n\nbody line 1a\nbody line 1b",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file2",
				Message:  "commit 2\n\nbody line 2a\nbody line 2b",
			})
			commits := asserts.NoError1(runtime.Git.CommitsInFeatureBranch(runtime.TestRunner, branch, gitdomain.BranchNameOrPanic("initial")))
			haveMessages := commits.Messages()
			// this method returns commit titles only, use CommitMessage() to get the full commit message for a particular commit
			wantMessages := gitdomain.NewCommitMessages("commit 1", "commit 2")
			must.Eq(t, wantMessages, haveMessages)
		})
		t.Run("feature branch contains no commits", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch := gitdomain.LocalBranchName("branch1")
			runtime.CreateBranch(branch, initial.BranchName())
			commits := asserts.NoError1(runtime.Git.CommitsInFeatureBranch(runtime, branch, gitdomain.BranchNameOrPanic("initial")))
			must.EqOp(t, 0, len(commits))
		})
	})

	t.Run("CurrentBranch", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		runtime.CheckoutBranch(initial)
		branch := gitdomain.LocalBranchName("branch1")
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CheckoutBranch(branch)
		branch = asserts.NoError1(runtime.Git.CurrentBranch(runtime)).GetOrPanic()
		must.EqOp(t, branch, branch)
		runtime.CheckoutBranch(initial)
		branch = asserts.NoError1(runtime.Git.CurrentBranch(runtime)).GetOrPanic()
		must.EqOp(t, initial, branch)
	})

	t.Run("CurrentBranchDuringRebase", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		runtime.CreateBranch("branch", "initial")
		runtime.CreateCommit(testgit.Commit{
			Branch:      "branch",
			FileContent: "branch content",
			FileName:    "file",
			Message:     "branch commit",
		})
		runtime.CreateCommit(testgit.Commit{
			Branch:      "initial",
			FileContent: "initial content",
			FileName:    "file",
			Message:     "initial commit",
		})
		runtime.CheckoutBranch("branch")
		err := runtime.RebaseAgainstBranch("initial")
		must.Error(t, err)
		rebaseInProgress := asserts.NoError1(runtime.Git.HasRebaseInProgress(runtime))
		must.True(t, rebaseInProgress)
		have := asserts.NoError1(runtime.Git.CurrentBranchDuringRebase(runtime)).GetOrPanic()
		must.EqOp(t, "branch", have)
	})

	t.Run("CurrentBranchHasTrackingBranch", func(t *testing.T) {
		t.Parallel()
		t.Run("has tracking branch", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.CreateGitTown(t)
			repoDir := t.TempDir()
			repo := testruntime.Clone(origin.TestRunner, repoDir)
			branch := gitdomain.LocalBranchName("branch")
			main := gitdomain.LocalBranchName("main")
			repo.CheckoutBranch(main)
			repo.CreateAndCheckoutFeatureBranch(branch, main)
			repo.PushBranchToRemote(branch, gitdomain.RemoteOrigin)
			have := repo.Git.CurrentBranchHasTrackingBranch(repo)
			must.True(t, have)
		})
		t.Run("has no tracking branch", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.CreateGitTown(t)
			repoDir := t.TempDir()
			repo := testruntime.Clone(origin.TestRunner, repoDir)
			branch := gitdomain.LocalBranchName("branch")
			main := gitdomain.LocalBranchName("main")
			repo.CheckoutBranch(main)
			repo.CreateAndCheckoutFeatureBranch(branch, main)
			have := repo.Git.CurrentBranchHasTrackingBranch(repo)
			must.False(t, have)
		})
	})

	t.Run("DefaultBranch", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		runtime.SetDefaultGitBranch("main")
		have := gitconfig.DefaultBranch(runtime)
		want := gitdomain.LocalBranchNameOpt("main")
		must.Eq(t, want, have)
	})

	t.Run("DetectPhantomMergeConflicts", func(t *testing.T) {
		t.Parallel()
		t.Run("legit phantom merge conflict", func(t *testing.T) {
			t.Parallel()
			mergeConflicts := []git.MergeConflict{
				{
					Root: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
					Parent: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
					ParentBase: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
					Current: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{
				{
					FilePath:   "file",
					Resolution: gitdomain.ConflictResolutionOurs,
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("permissions differ", func(t *testing.T) {
			t.Parallel()
			mergeConflicts := []git.MergeConflict{
				{
					Root: Some(git.Blob{
						FilePath:   "file",
						Permission: "100644",
						SHA:        "111111",
					}),
					Parent: Some(git.Blob{
						FilePath:   "file",
						Permission: "100644",
						SHA:        "111111",
					}),
					ParentBase: Some(git.Blob{
						FilePath:   "file",
						Permission: "100644",
						SHA:        "111111",
					}),
					Current: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("current branch does not contain the parent version of the file", func(t *testing.T) {
			t.Parallel()
			mergeConflicts := []git.MergeConflict{
				{
					Root: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
					Parent: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
					ParentBase: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "222222",
					}),
					Current: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "333333",
					}),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("file checksums between parent and main differ", func(t *testing.T) {
			t.Parallel()
			mergeConflicts := []git.MergeConflict{
				{
					Root: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "111111",
					}),
					Parent: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "222222",
					}),
					ParentBase: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "222222",
					}),
					Current: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "222222",
					}),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("file names between parent and main differ", func(t *testing.T) {
			t.Parallel()
			mergeConflicts := []git.MergeConflict{
				{
					Root: Some(git.Blob{
						FilePath:   "file-1",
						Permission: "100755",
						SHA:        "111111",
					}),
					Parent: Some(git.Blob{
						FilePath:   "file-2",
						Permission: "100755",
						SHA:        "111111",
					}),
					ParentBase: Some(git.Blob{
						FilePath:   "file-2",
						Permission: "100755",
						SHA:        "111111",
					}),
					Current: Some(git.Blob{
						FilePath:   "file-2",
						Permission: "100755",
						SHA:        "111111",
					}),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("current branch modified the file", func(t *testing.T) {
			t.Parallel()
			parentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       Some(parentFile),
					Parent:     Some(parentFile),
					ParentBase: Some(parentFile),
					Current: Some(git.Blob{
						FilePath:   "file",
						Permission: "100755",
						SHA:        "222222",
					}),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{
				{
					FilePath:   "file",
					Resolution: gitdomain.ConflictResolutionOurs,
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("branch has no parent", func(t *testing.T) {
			t.Parallel()
			parentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       Some(parentFile),
					Parent:     Some(parentFile),
					ParentBase: Some(parentFile),
					Current:    Some(parentFile),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, None[gitdomain.LocalBranchName](), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("parent is the root branch", func(t *testing.T) {
			t.Parallel()
			parentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       Some(parentFile),
					Parent:     Some(parentFile),
					ParentBase: Some(parentFile),
					Current:    Some(parentFile),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("main"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("no merge conflicts", func(t *testing.T) {
			t.Parallel()
			have := git.DetectPhantomMergeConflicts([]git.MergeConflict{}, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("file doesn't exist on the parent", func(t *testing.T) {
			t.Parallel()
			currentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       None[git.Blob](),
					Parent:     None[git.Blob](),
					ParentBase: None[git.Blob](),
					Current:    Some(currentFile),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("file is deleted on the current branch", func(t *testing.T) {
			t.Parallel()
			parentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       Some(parentFile),
					Parent:     Some(parentFile),
					ParentBase: Some(parentFile),
					Current:    None[git.Blob](),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("file doesn't exist on the root branch", func(t *testing.T) {
			t.Parallel()
			parentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       None[git.Blob](),
					Parent:     Some(parentFile),
					ParentBase: Some(parentFile),
					Current:    Some(parentFile),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("no information about the merge base of current branch and parent", func(t *testing.T) {
			t.Parallel()
			parentFile := git.Blob{
				FilePath:   "file",
				Permission: "100755",
				SHA:        "111111",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       Some(parentFile),
					Parent:     Some(parentFile),
					ParentBase: None[git.Blob](),
					Current:    Some(parentFile),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{}
			must.Eq(t, want, have)
		})
		t.Run("multiple merge conflicts", func(t *testing.T) {
			t.Parallel()
			phantomFile1 := git.Blob{
				FilePath:   "phantom-1",
				Permission: "100755",
				SHA:        "111111",
			}
			phantomFile2 := git.Blob{
				FilePath:   "phantom-2",
				Permission: "100644",
				SHA:        "222222",
			}
			realFile := git.Blob{
				FilePath:   "real",
				Permission: "100755",
				SHA:        "333333",
			}
			mergeConflicts := []git.MergeConflict{
				{
					Root:       Some(phantomFile1),
					Parent:     Some(phantomFile1),
					ParentBase: Some(phantomFile1),
					Current:    Some(phantomFile1),
				},
				{
					Root: Some(git.Blob{
						FilePath:   "real",
						Permission: "100755",
						SHA:        "444444",
					}),
					Parent:     Some(realFile),
					ParentBase: Some(realFile),
					Current:    Some(realFile),
				},
				{
					Root:       Some(phantomFile2),
					Parent:     Some(phantomFile2),
					ParentBase: Some(phantomFile2),
					Current:    Some(phantomFile2),
				},
			}
			have := git.DetectPhantomMergeConflicts(mergeConflicts, gitdomain.LocalBranchNameOpt("alpha"), "main")
			want := []git.PhantomConflict{
				{
					FilePath:   "phantom-1",
					Resolution: gitdomain.ConflictResolutionOurs,
				},
				{
					FilePath:   "phantom-2",
					Resolution: gitdomain.ConflictResolutionOurs,
				},
			}
			must.Eq(t, want, have)
		})
	})

	t.Run("FirstCommitMessageInBranch", func(t *testing.T) {
		t.Parallel()
		t.Run("branch is empty", func(t *testing.T) {
			t.Parallel()
			repo := testruntime.CreateGitTown(t)
			must.NoError(t, repo.Git.CreateAndCheckoutBranch(repo.TestRunner, "branch"))
			have := asserts.NoError1(repo.Git.FirstCommitMessageInBranch(repo.TestRunner, "branch", "main"))
			must.Eq(t, None[gitdomain.CommitMessage](), have)
		})
		t.Run("branch has one commit", func(t *testing.T) {
			t.Parallel()
			repo := testruntime.CreateGitTown(t)
			branch := gitdomain.LocalBranchName("branch")
			main := gitdomain.LocalBranchName("main")
			repo.CreateFeatureBranch(branch, main.BranchName())
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file",
				Message:  "my commit message",
			})
			have := asserts.NoError1(repo.Git.FirstCommitMessageInBranch(repo.TestRunner, branch.BranchName(), main.BranchName()))
			want := Some(gitdomain.CommitMessage("my commit message"))
			must.Eq(t, want, have)
		})
		t.Run("branch has multiple commits", func(t *testing.T) {
			t.Parallel()
			repo := testruntime.CreateGitTown(t)
			branch := gitdomain.LocalBranchName("branch")
			main := gitdomain.LocalBranchName("main")
			repo.CreateFeatureBranch(branch, main.BranchName())
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file_1",
				Message:  "commit message 1",
			})
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file_2",
				Message:  "commit message 2",
			})
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file_3",
				Message:  "commit message 3",
			})
			have := asserts.NoError1(repo.Git.FirstCommitMessageInBranch(repo.TestRunner, branch.BranchName(), main.BranchName()))
			want := Some(gitdomain.CommitMessage("commit message 1"))
			must.Eq(t, want, have)
		})
		t.Run("branch doesn't exist", func(t *testing.T) {
			t.Parallel()
			repo := testruntime.CreateGitTown(t)
			_, err := repo.Git.FirstCommitMessageInBranch(repo.TestRunner, "zonk", "main")
			must.Error(t, err)
		})
		t.Run("branch exists only at the remote", func(t *testing.T) {
			t.Parallel()
			origin := testruntime.CreateGitTown(t)
			repoDir := t.TempDir()
			repo := testruntime.Clone(origin.TestRunner, repoDir)
			branch := gitdomain.LocalBranchName("branch")
			main := gitdomain.RemoteBranchName("origin/main")
			repo.CreateFeatureBranch(branch, main.BranchName())
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file_1",
				Message:  "commit message 1",
			})
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file_2",
				Message:  "commit message 2",
			})
			repo.CreateCommit(testgit.Commit{
				Branch:   branch,
				FileName: "file_3",
				Message:  "commit message 3",
			})
			repo.PushBranchToRemote(branch, gitdomain.RemoteOrigin)
			repo.CheckoutBranch(main.LocalBranchName())
			asserts.NoError(repo.Git.DeleteLocalBranch(repo.TestRunner, branch))
			have := asserts.NoError1(repo.Git.FirstCommitMessageInBranch(repo.TestRunner, "origin/branch", main.BranchName()))
			want := Some(gitdomain.CommitMessage("commit message 1"))
			must.Eq(t, want, have)
		})
	})

	t.Run("FirstExistingBranch", func(t *testing.T) {
		t.Parallel()
		t.Run("first branch matches", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch1 := gitdomain.LocalBranchName("b1")
			branch2 := gitdomain.LocalBranchName("b2")
			runtime.CreateBranch(branch1, initial.BranchName())
			runtime.CreateBranch(branch2, initial.BranchName())
			have := runtime.Git.FirstExistingBranch(runtime, branch1, branch2)
			want := Some(branch1)
			must.Eq(t, want, have)
		})
		t.Run("second branch matches", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch1 := gitdomain.LocalBranchName("b1")
			branch2 := gitdomain.LocalBranchName("b2")
			runtime.CreateBranch(branch2, initial.BranchName())
			have := runtime.Git.FirstExistingBranch(runtime, branch1, branch2)
			want := Some(branch2)
			must.Eq(t, want, have)
		})
		t.Run("no branch matches", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch1 := gitdomain.LocalBranchName("b1")
			branch2 := gitdomain.LocalBranchName("b2")
			have := runtime.Git.FirstExistingBranch(runtime, branch1, branch2)
			want := None[gitdomain.LocalBranchName]()
			must.EqOp(t, want, have)
		})
	})

	t.Run("MergeConflicts", func(t *testing.T) {
		t.Parallel()
		t.Run("no file conflicts", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			// the parent location doesn't exist, which would cause an error if Git Town ran any Git commands
			have, err := runtime.Git.MergeConflicts(runtime.TestRunner, git.FileConflicts{}, "nonexistent", initial)
			must.NoError(t, err)
			must.Eq(t, git.MergeConflicts{}, have)
		})
		t.Run("parent has no new commits since the current branch was created", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content 1",
				FileName:    "file1",
				Message:     "root commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content 2",
				FileName:    "file2",
				Message:     "root commit 2",
			})
			parent := gitdomain.LocalBranchName("parent")
			runtime.CreateBranch(parent, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content 1",
				FileName:    "file1",
				Message:     "parent commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content 2",
				FileName:    "file2",
				Message:     "parent commit 2",
			})
			child := gitdomain.LocalBranchName("child")
			runtime.CreateBranch(child, parent.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      child,
				FileContent: "child content 1",
				FileName:    "file1",
				Message:     "child commit 1",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      child,
				FileContent: "child content 2",
				FileName:    "file2",
				Message:     "child commit 2",
			})
			parentLocation := runtime.SHAforBranch(parent).Location()
			childFile1 := contentBlob(t, runtime, child.Location(), "file1")
			childFile2 := contentBlob(t, runtime, child.Location(), "file2")
			parentFile1 := contentBlob(t, runtime, parentLocation, "file1")
			parentFile2 := contentBlob(t, runtime, parentLocation, "file2")
			rootFile1 := contentBlob(t, runtime, initial.Location(), "file1")
			rootFile2 := contentBlob(t, runtime, initial.Location(), "file2")
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: Some(childFile1)},
				{CurrentBranchChange: Some(childFile2)},
			}
			have, err := runtime.Git.MergeConflicts(runtime.TestRunner, fileConflicts, parentLocation, initial)
			must.NoError(t, err)
			want := git.MergeConflicts{
				{
					Current:    Some(childFile1),
					Parent:     Some(parentFile1),
					ParentBase: Some(parentFile1),
					Root:       Some(rootFile1),
				},
				{
					Current:    Some(childFile2),
					Parent:     Some(parentFile2),
					ParentBase: Some(parentFile2),
					Root:       Some(rootFile2),
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("parent received new commits after the current branch was created", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content",
				FileName:    "file",
				Message:     "root commit",
			})
			parent := gitdomain.LocalBranchName("parent")
			runtime.CreateBranch(parent, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content 1",
				FileName:    "file",
				Message:     "parent commit 1",
			})
			parentBaseLocation := runtime.SHAforBranch(parent).Location()
			child := gitdomain.LocalBranchName("child")
			runtime.CreateBranch(child, parent.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content 2",
				FileName:    "file",
				Message:     "parent commit 2",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      child,
				FileContent: "child content",
				FileName:    "file",
				Message:     "child commit",
			})
			parentLocation := runtime.SHAforBranch(parent).Location()
			childFile := contentBlob(t, runtime, child.Location(), "file")
			parentFile := contentBlob(t, runtime, parentLocation, "file")
			parentBaseFile := contentBlob(t, runtime, parentBaseLocation, "file")
			rootFile := contentBlob(t, runtime, initial.Location(), "file")
			must.NotEq(t, parentFile, parentBaseFile)
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: Some(childFile)},
			}
			have, err := runtime.Git.MergeConflicts(runtime.TestRunner, fileConflicts, parentLocation, initial)
			must.NoError(t, err)
			want := git.MergeConflicts{
				{
					Current:    Some(childFile),
					Parent:     Some(parentFile),
					ParentBase: Some(parentBaseFile),
					Root:       Some(rootFile),
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("file doesn't exist at the merge base and the root branch", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			parent := gitdomain.LocalBranchName("parent")
			runtime.CreateBranch(parent, initial.BranchName())
			child := gitdomain.LocalBranchName("child")
			runtime.CreateBranch(child, parent.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content",
				FileName:    "file",
				Message:     "parent commit",
			})
			runtime.CreateCommit(testgit.Commit{
				Branch:      child,
				FileContent: "child content",
				FileName:    "file",
				Message:     "child commit",
			})
			parentLocation := runtime.SHAforBranch(parent).Location()
			childFile := contentBlob(t, runtime, child.Location(), "file")
			parentFile := contentBlob(t, runtime, parentLocation, "file")
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: Some(childFile)},
			}
			have, err := runtime.Git.MergeConflicts(runtime.TestRunner, fileConflicts, parentLocation, initial)
			must.NoError(t, err)
			want := git.MergeConflicts{
				{
					Current:    Some(childFile),
					Parent:     Some(parentFile),
					ParentBase: None[git.Blob](),
					Root:       None[git.Blob](),
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("file is deleted on the current branch", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content",
				FileName:    "file",
				Message:     "root commit",
			})
			parent := gitdomain.LocalBranchName("parent")
			runtime.CreateBranch(parent, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content",
				FileName:    "file",
				Message:     "parent commit",
			})
			child := gitdomain.LocalBranchName("child")
			runtime.CreateBranch(child, parent.BranchName())
			runtime.CheckoutBranch(child)
			runtime.MustRun("git", "rm", "file")
			runtime.MustRun("git", "commit", "-m", "delete file")
			parentLocation := runtime.SHAforBranch(parent).Location()
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: None[git.Blob]()},
			}
			have, err := runtime.Git.MergeConflicts(runtime.TestRunner, fileConflicts, parentLocation, initial)
			must.NoError(t, err)
			want := git.MergeConflicts{
				{
					Current:    None[git.Blob](),
					Parent:     None[git.Blob](),
					ParentBase: None[git.Blob](),
					Root:       None[git.Blob](),
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("current branch and parent have multiple merge bases", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content",
				FileName:    "file",
				Message:     "root commit",
			})
			parent := gitdomain.LocalBranchName("parent")
			runtime.CreateBranch(parent, initial.BranchName())
			child := gitdomain.LocalBranchName("child")
			runtime.CreateBranch(child, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content",
				FileName:    "parent_file",
				Message:     "parent commit",
			})
			parentCommit := runtime.SHAforBranch(parent)
			runtime.CreateCommit(testgit.Commit{
				Branch:      child,
				FileContent: "child content",
				FileName:    "child_file",
				Message:     "child commit",
			})
			childCommit := runtime.SHAforBranch(child)
			// create a criss-cross merge: each branch merges the other branch's commit
			runtime.CheckoutBranch(parent)
			runtime.MustRun("git", "merge", "--no-edit", childCommit.String())
			runtime.CheckoutBranch(child)
			runtime.MustRun("git", "merge", "--no-edit", parentCommit.String())
			parentLocation := runtime.SHAforBranch(parent).Location()
			mergeBases := runtime.MustQuery("git", "merge-base", "--all", parentLocation.String(), "HEAD")
			must.SliceLen(t, 2, stringslice.NonEmptyLines(mergeBases))
			childFile := contentBlob(t, runtime, child.Location(), "file")
			parentFile := contentBlob(t, runtime, parentLocation, "file")
			rootFile := contentBlob(t, runtime, initial.Location(), "file")
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: Some(childFile)},
			}
			have, err := runtime.Git.MergeConflicts(runtime.TestRunner, fileConflicts, parentLocation, initial)
			must.NoError(t, err)
			want := git.MergeConflicts{
				{
					Current:    Some(childFile),
					Parent:     Some(parentFile),
					ParentBase: None[git.Blob](),
					Root:       Some(rootFile),
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("current branch and parent have no common history", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content",
				FileName:    "file",
				Message:     "root commit",
			})
			parent := gitdomain.LocalBranchName("parent")
			runtime.CreateBranch(parent, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      parent,
				FileContent: "parent content",
				FileName:    "file",
				Message:     "parent commit",
			})
			child := gitdomain.LocalBranchName("child")
			runtime.MustRun("git", "checkout", "--orphan", child.String())
			runtime.CreateFile("file", "child content")
			runtime.MustRun("git", "add", "file")
			runtime.MustRun("git", "commit", "-m", "child commit")
			parentLocation := runtime.SHAforBranch(parent).Location()
			childFile := contentBlob(t, runtime, child.Location(), "file")
			parentFile := contentBlob(t, runtime, parentLocation, "file")
			rootFile := contentBlob(t, runtime, initial.Location(), "file")
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: Some(childFile)},
			}
			// use the production runner because it preserves the exit code of failed Git commands
			backendRunner := subshell.BackendRunner{
				Dir:             Some(runtime.WorkingDir),
				Verbose:         false,
				CommandsCounter: NewMutable(new(gohacks.Counter)),
			}
			have, err := runtime.Git.MergeConflicts(backendRunner, fileConflicts, parentLocation, initial)
			must.NoError(t, err)
			want := git.MergeConflicts{
				{
					Current:    Some(childFile),
					Parent:     Some(parentFile),
					ParentBase: None[git.Blob](),
					Root:       Some(rootFile),
				},
			}
			must.Eq(t, want, have)
		})
		t.Run("parent location doesn't exist", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateCommit(testgit.Commit{
				Branch:      initial,
				FileContent: "root content",
				FileName:    "file",
				Message:     "root commit",
			})
			rootFile := contentBlob(t, runtime, initial.Location(), "file")
			fileConflicts := git.FileConflicts{
				{CurrentBranchChange: Some(rootFile)},
			}
			backendRunner := subshell.BackendRunner{
				Dir:             Some(runtime.WorkingDir),
				Verbose:         false,
				CommandsCounter: NewMutable(new(gohacks.Counter)),
			}
			_, err := runtime.Git.MergeConflicts(backendRunner, fileConflicts, "nonexistent", initial)
			must.Error(t, err)
		})
	})

	t.Run("MergeFastForward", func(t *testing.T) {
		t.Parallel()
		branch := gitdomain.LocalBranchName("branch")
		runtime := testruntime.Create(t)
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch,
			FileContent: "file1",
			FileName:    "file1",
			Message:     "first commit",
		})
		runtime.CheckoutBranch(initial) // CreateCommit checks out `branch`, go back to `initial`.
		asserts.NoError(runtime.Git.MergeFastForward(runtime.TestRunner, branch.BranchName()))
		commits := asserts.NoError1(runtime.Git.CommitsInPerennialBranch(runtime)) // Current branch.
		haveMessages := commits.Messages()
		wantMessages := gitdomain.NewCommitMessages("first commit", "initial commit")
		must.Eq(t, wantMessages, haveMessages)
	})

	t.Run("MergeNoFastForward", func(t *testing.T) {
		t.Parallel()
		branch := gitdomain.LocalBranchName("branch")
		runtime := testruntime.Create(t)
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch,
			FileContent: "file1",
			FileName:    "file1",
			Message:     "first commit",
		})
		runtime.CheckoutBranch(initial) // CreateCommit checks out `branch`, go back to `initial`.
		asserts.NoError(runtime.Git.MergeNoFastForward(runtime.TestRunner, configdomain.UseDefaultMessage(), branch))
		commits := asserts.NoError1(runtime.Git.CommitsInPerennialBranch(runtime)) // Current branch.
		haveMessages := commits.Messages()
		wantMessages := gitdomain.NewCommitMessages("Merge branch 'branch' into initial", "initial commit", "first commit")
		must.SliceContainsAll(t, wantMessages, haveMessages)
	})

	t.Run("MergeNoFastForwardWithCommitMessage", func(t *testing.T) {
		t.Parallel()
		branch := gitdomain.LocalBranchName("branch")
		runtime := testruntime.Create(t)
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch,
			FileContent: "file1",
			FileName:    "file1",
			Message:     "first commit",
		})
		mergeMessage := gitdomain.CommitMessage("merge message")
		runtime.CheckoutBranch(initial) // CreateCommit checks out `branch`, go back to `initial`.
		asserts.NoError(runtime.Git.MergeNoFastForward(runtime.TestRunner, configdomain.UseCustomMessage(mergeMessage), branch))
		commits := asserts.NoError1(runtime.Git.CommitsInPerennialBranch(runtime)) // Current branch.
		haveMessages := commits.Messages()
		wantMessages := gitdomain.NewCommitMessages("merge message", "initial commit", "first commit")
		must.SliceContainsAll(t, wantMessages, haveMessages)
	})

	t.Run("NewUnmergedStage", func(t *testing.T) {
		t.Parallel()
		tests := map[int]git.UnmergedStage{
			1: git.UnmergedStageBase,
			2: git.UnmergedStageCurrentBranch,
			3: git.UnmergedStageIncoming,
		}
		for give, want := range tests {
			have := asserts.NoError1(git.NewUnmergedStage(give))
			must.Eq(t, want, have)
		}
	})

	t.Run("PreviouslyCheckedOutBranch", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		runtime.CreateBranch("feature1", initial.BranchName())
		runtime.CreateBranch("feature2", initial.BranchName())
		runtime.CheckoutBranch("feature1")
		runtime.CheckoutBranch("feature2")
		have := runtime.Git.PreviouslyCheckedOutBranch(runtime.TestRunner)
		must.Eq(t, gitdomain.LocalBranchNameOpt("feature1"), have)
	})

	t.Run("RebaseInProgress", func(t *testing.T) {
		t.Parallel()
		t.Run("not in progress", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			repoStatus := asserts.NoError1(runtime.Git.RepoStatus(runtime))
			must.False(t, repoStatus.RebaseInProgress)
		})
		t.Run("in progress", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			branch1 := gitdomain.LocalBranchName("branch1")
			runtime.CreateBranch(branch1, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch1,
				FileContent: "content 1",
				FileName:    "file",
				Message:     "commit 1",
			})
			branch2 := gitdomain.LocalBranchName("branch2")
			runtime.CreateBranch(branch2, initial.BranchName())
			runtime.CreateCommit(testgit.Commit{
				Branch:      branch2,
				FileContent: "content 2",
				FileName:    "file",
				Message:     "commit 2",
			})
			runtime.CheckoutBranch(branch2)
			err := runtime.RebaseAgainstBranch(branch1)
			must.Error(t, err)
			repoStatus := asserts.NoError1(runtime.Git.RepoStatus(runtime))
			must.True(t, repoStatus.RebaseInProgress)
		})
	})

	t.Run("Remotes", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		origin := testruntime.Create(t)
		runtime.AddRemote(gitdomain.RemoteOrigin, origin.WorkingDir)
		remotes := asserts.NoError1(runtime.Git.Remotes(runtime.TestRunner))
		must.Eq(t, gitdomain.Remotes{gitdomain.RemoteOrigin}, remotes)
	})

	t.Run("RepoStatus", func(t *testing.T) {
		t.Run("OpenChanges", func(t *testing.T) {
			t.Parallel()
			t.Run("no open changes", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
				must.False(t, have.OpenChanges)
			})
			t.Run("has open changes", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateFile("foo", "bar")
				have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
				must.True(t, have.OpenChanges)
			})
			t.Run("during rebase", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				branch1 := gitdomain.LocalBranchName("branch1")
				runtime.CreateBranch(branch1, initial.BranchName())
				runtime.CheckoutBranch(branch1)
				runtime.CreateCommit(testgit.Commit{
					Branch:      branch1,
					FileContent: "content on branch1",
					FileName:    "file",
					Message:     "Create file",
				})
				runtime.CheckoutBranch(initial)
				runtime.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content on initial",
					FileName:    "file",
					Message:     "Create file1",
				})
				_ = runtime.RebaseAgainstBranch(branch1) // this is expected to fail
				have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
				must.False(t, have.OpenChanges)
			})
			t.Run("during merge conflict", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				branch1 := gitdomain.LocalBranchName("branch1")
				runtime.CreateBranch(branch1, initial.BranchName())
				runtime.CheckoutBranch(branch1)
				runtime.CreateCommit(testgit.Commit{
					Branch:      branch1,
					FileContent: "content on branch1",
					FileName:    "file",
					Message:     "Create file",
				})
				runtime.CheckoutBranch(initial)
				runtime.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "content on initial",
					FileName:    "file",
					Message:     "Create file1",
				})
				_ = runtime.MergeBranch(branch1) // this is expected to fail
				have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
				must.False(t, have.OpenChanges)
			})
			t.Run("unstashed conflicting changes", func(t *testing.T) {
				t.Parallel()
				runtime := testruntime.Create(t)
				runtime.CreateFile("file", "stashed content")
				runtime.StashOpenFiles()
				runtime.CreateCommit(testgit.Commit{
					Branch:      initial,
					FileContent: "committed content",
					FileName:    "file",
					Message:     "Create file",
				})
				_ = runtime.UnstashOpenFiles() // this is expected to fail
				have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
				must.True(t, have.OpenChanges)
			})

			t.Run("status.short enabled", func(t *testing.T) {
				t.Parallel()
				t.Run("no open changes", func(t *testing.T) {
					t.Parallel()
					runtime := testruntime.Create(t)
					asserts.NoError(runtime.Run("git", "config", "status.short", "true"))
					have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
					must.False(t, have.OpenChanges)
				})
				t.Run("open changes", func(t *testing.T) {
					t.Parallel()
					runtime := testruntime.Create(t)
					runtime.CreateFile("file", "stashed content")
					asserts.NoError(runtime.Run("git", "config", "status.short", "true"))
					have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
					must.True(t, have.OpenChanges)
				})
			})

			t.Run("status.branch enabled", func(t *testing.T) {
				t.Parallel()
				t.Run("no open changes", func(t *testing.T) {
					t.Parallel()
					runtime := testruntime.Create(t)
					asserts.NoError(runtime.Run("git", "config", "status.branch", "true"))
					have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
					must.False(t, have.OpenChanges)
				})
				t.Run("open changes", func(t *testing.T) {
					t.Parallel()
					runtime := testruntime.Create(t)
					runtime.CreateFile("file", "stashed content")
					asserts.NoError(runtime.Run("git", "config", "status.branch", "true"))
					have := asserts.NoError1(runtime.Git.RepoStatus(runtime))
					must.True(t, have.OpenChanges)
				})
			})
		})
	})

	t.Run("ResetCurrentBranchToSHA", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		branch1 := gitdomain.LocalBranchName("branch1")
		runtime.CreateBranch(branch1, initial.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch1,
			FileContent: "file1",
			FileName:    "file1",
			Message:     "commit 1",
		})
		branch2 := gitdomain.LocalBranchName("branch2")
		runtime.CreateBranch(branch2, branch1.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch2,
			FileContent: "file2",
			FileName:    "file2",
			Message:     "commit 2",
		})
		branch1SHA := runtime.SHAforBranch(branch1)
		branch2SHA := runtime.SHAforBranch(branch2)
		must.NotEqOp(t, branch1SHA, branch2SHA)
		runtime.CheckoutBranch(branch1)
		asserts.NoError(runtime.Git.ResetCurrentBranchToSHA(runtime, branch2SHA))
		newBranch1SHA := runtime.SHAforBranch(branch1)
		must.EqOp(t, newBranch1SHA, branch2SHA)
	})

	t.Run("RootDirectory", func(t *testing.T) {
		t.Parallel()
		t.Run("inside a Git repo", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			have := runtime.Git.RootDirectory(runtime.TestRunner)
			must.True(t, have.IsSome())
		})
		t.Run("outside a Git repo", func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			runner := subshell.BackendRunner{
				Dir:             Some(dir),
				Verbose:         false,
				CommandsCounter: NewMutable(new(gohacks.Counter)),
			}
			cmds := git.Commands{
				CurrentBranchCache: &cache.WithPrevious[gitdomain.LocalBranchName]{},
				RemotesCache:       &cache.Cache[gitdomain.Remotes]{},
			}
			have := cmds.RootDirectory(runner)
			must.True(t, have.IsNone())
		})
	})

	t.Run("ShortenSHA", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		branch := gitdomain.LocalBranchName("branch")
		runtime.CreateBranch(branch, initial.BranchName())
		runtime.CreateCommit(testgit.Commit{
			Branch:      branch,
			FileContent: "file1",
			FileName:    "file1",
			Message:     "first commit",
		})
		commits := asserts.NoError1(runtime.Git.CommitsInBranch(runtime.TestRunner, "branch", gitdomain.LocalBranchNameOpt("initial")))
		have := asserts.NoError1(runtime.Git.ShortenSHA(runtime, commits[0].SHA))
		must.True(t, len(commits[0].SHA.String()) == 40)
		must.True(t, len(have.String()) == 7)
		must.EqOp(t, have.String(), commits[0].SHA.String()[:7])
	})

	t.Run("StashEntries", func(t *testing.T) {
		t.Parallel()
		t.Run("some stash entries", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			runtime.CreateFile("file1", "content")
			runtime.StashOpenFiles()
			runtime.CreateFile("file2", "content")
			runtime.StashOpenFiles()
			have := asserts.NoError1(runtime.Git.StashSize(runtime.TestRunner))
			want := gitdomain.StashSize(2)
			must.EqOp(t, want, have)
		})
		t.Run("no stash entries", func(t *testing.T) {
			t.Parallel()
			runtime := testruntime.Create(t)
			have := asserts.NoError1(runtime.Git.StashSize(runtime.TestRunner))
			want := gitdomain.StashSize(0)
			must.EqOp(t, want, have)
		})
	})

	t.Run("UncommittedFiles", func(t *testing.T) {
		t.Parallel()
		runtime := testruntime.Create(t)
		runtime.CreateFile("f1.txt", "one")
		runtime.CreateFile("f2.txt", "two")
		files := asserts.NoError1(runtime.Git.UncommittedFiles(runtime.TestRunner))
		must.Eq(t, []string{"f1.txt", "f2.txt"}, files)
	})

	t.Run("lastBranchInRef", func(t *testing.T) {
		t.Parallel()
		tests := map[string]string{
			"":                         "",
			"refs/remotes/origin/main": "main",
		}
		for give, want := range tests {
			have := git.LastBranchInRef(give)
			must.EqOp(t, want, have)
		}
	})
}

// contentBlob provides information about the content blob of the file with the given path at the given location.
func contentBlob(t *testing.T, runtime commands.TestCommands, location gitdomain.Location, filePath string) git.Blob {
	t.Helper()
	blobOpt, err := runtime.Git.ContentBlobInfo(runtime.TestRunner, location, filePath)
	must.NoError(t, err)
	blob, hasBlob := blobOpt.Get()
	must.True(t, hasBlob)
	return blob
}
