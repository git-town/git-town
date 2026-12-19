package git_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/git"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestParseLsFilesUnmergedLine(t *testing.T) {
	t.Parallel()

	t.Run("base stage", func(t *testing.T) {
		t.Parallel()
		give := `100755 9f8f8acb41baba910c147c21eb61c55cf6d0447b 1	file`
		haveBlobInfo, haveStage, havePath, err := git.ParseLsFilesUnmergedLine(give)
		must.NoError(t, err)
		wantBlobInfo := git.Blob{
			FilePath:   "file",
			Permission: "100755",
			SHA:        "9f8f8acb41baba910c147c21eb61c55cf6d0447b",
		}
		must.Eq(t, wantBlobInfo, haveBlobInfo)
		wantStage := git.UnmergedStageBase
		must.Eq(t, wantStage, haveStage)
		wantPath := "file"
		must.Eq(t, wantPath, havePath)
	})

	t.Run("current branch stage", func(t *testing.T) {
		t.Parallel()
		give := `100755 9f8f8acb41baba910c147c21eb61c55cf6d0447b 2	file`
		haveBlobInfo, haveStage, havePath, err := git.ParseLsFilesUnmergedLine(give)
		must.NoError(t, err)
		wantBlobInfo := git.Blob{
			FilePath:   "file",
			Permission: "100755",
			SHA:        "9f8f8acb41baba910c147c21eb61c55cf6d0447b",
		}
		must.Eq(t, wantBlobInfo, haveBlobInfo)
		wantStage := git.UnmergedStageCurrentBranch
		must.Eq(t, wantStage, haveStage)
		wantPath := "file"
		must.Eq(t, wantPath, havePath)
	})

	t.Run("incoming stage", func(t *testing.T) {
		t.Parallel()
		give := `100755 9f8f8acb41baba910c147c21eb61c55cf6d0447b 3	file`
		haveBlobInfo, haveStage, havePath, err := git.ParseLsFilesUnmergedLine(give)
		must.NoError(t, err)
		wantBlobInfo := git.Blob{
			FilePath:   "file",
			Permission: "100755",
			SHA:        "9f8f8acb41baba910c147c21eb61c55cf6d0447b",
		}
		must.Eq(t, wantBlobInfo, haveBlobInfo)
		wantStage := git.UnmergedStageIncoming
		must.Eq(t, wantStage, haveStage)
		wantPath := "file"
		must.Eq(t, wantPath, havePath)
	})
}

func TestParseLsFilesUnmergedOutput(t *testing.T) {
	t.Parallel()

	t.Run("conflicting changes", func(t *testing.T) {
		t.Parallel()
		give := `
			100755 c887ff2255bb9e9440f9456bcf8d310bc8d718d4 2	file
			100755 ece1e56bf2125e5b114644258872f04bc375ba69 3	file`
		have, err := git.ParseLsFilesUnmergedOutput(give)
		want := []git.FileConflict{
			{
				BaseChange: None[git.Blob](),
				CurrentBranchChange: Some(git.Blob{
					FilePath:   "file",
					Permission: "100755",
					SHA:        "c887ff2255bb9e9440f9456bcf8d310bc8d718d4",
				}),
				IncomingChange: Some(git.Blob{
					FilePath:   "file",
					Permission: "100755",
					SHA:        "ece1e56bf2125e5b114644258872f04bc375ba69",
				}),
			},
		}
		must.NoError(t, err)
		must.Eq(t, want, have)
	})

	t.Run("file deleted on current branch", func(t *testing.T) {
		t.Parallel()
		give := `
			100755 9f8f8acb41baba910c147c21eb61c55cf6d0447b 1	file
			100755 554e589880fc9e46b8b313499d325337187b1ee1 3	file`
		have, err := git.ParseLsFilesUnmergedOutput(give)
		want := []git.FileConflict{
			{
				BaseChange: Some(git.Blob{
					FilePath:   "file",
					Permission: "100755",
					SHA:        "9f8f8acb41baba910c147c21eb61c55cf6d0447b",
				}),
				CurrentBranchChange: None[git.Blob](),
				IncomingChange: Some(git.Blob{
					FilePath:   "file",
					Permission: "100755",
					SHA:        "554e589880fc9e46b8b313499d325337187b1ee1",
				}),
			},
		}
		must.NoError(t, err)
		must.Eq(t, want, have)
	})

	t.Run("file deleted on incoming branch", func(t *testing.T) {
		t.Parallel()
		give := `
			100755 9f8f8acb41baba910c147c21eb61c55cf6d0447b 1	file
			100755 554e589880fc9e46b8b313499d325337187b1ee1 2	file`
		have, err := git.ParseLsFilesUnmergedOutput(give)
		want := []git.FileConflict{
			{
				BaseChange: Some(git.Blob{
					FilePath:   "file",
					Permission: "100755",
					SHA:        "9f8f8acb41baba910c147c21eb61c55cf6d0447b",
				}),
				CurrentBranchChange: Some(git.Blob{
					FilePath:   "file",
					Permission: "100755",
					SHA:        "554e589880fc9e46b8b313499d325337187b1ee1",
				}),
				IncomingChange: None[git.Blob](),
			},
		}
		must.NoError(t, err)
		must.Eq(t, want, have)
	})

	t.Run("multiple conflicting files", func(t *testing.T) {
		t.Parallel()
		give := `
			100755 1111111111111111111111111111111111111111 2	file-1
			100755 2222222222222222222222222222222222222222 3	file-1
			100755 3333333333333333333333333333333333333333 2	file-2
			100755 4444444444444444444444444444444444444444 3	file-2
			100755 5555555555555555555555555555555555555555 2	file-3
			100755 6666666666666666666666666666666666666666 3	file-3`
		have, err := git.ParseLsFilesUnmergedOutput(give)
		want := []git.FileConflict{
			{
				BaseChange: None[git.Blob](),
				CurrentBranchChange: Some(git.Blob{
					FilePath:   "file-1",
					Permission: "100755",
					SHA:        "1111111111111111111111111111111111111111",
				}),
				IncomingChange: Some(git.Blob{
					FilePath:   "file-1",
					Permission: "100755",
					SHA:        "2222222222222222222222222222222222222222",
				}),
			},
			{
				BaseChange: None[git.Blob](),
				CurrentBranchChange: Some(git.Blob{
					FilePath:   "file-2",
					Permission: "100755",
					SHA:        "3333333333333333333333333333333333333333",
				}),
				IncomingChange: Some(git.Blob{
					FilePath:   "file-2",
					Permission: "100755",
					SHA:        "4444444444444444444444444444444444444444",
				}),
			},
			{
				BaseChange: None[git.Blob](),
				CurrentBranchChange: Some(git.Blob{
					FilePath:   "file-3",
					Permission: "100755",
					SHA:        "5555555555555555555555555555555555555555",
				}),
				IncomingChange: Some(git.Blob{
					FilePath:   "file-3",
					Permission: "100755",
					SHA:        "6666666666666666666666666666666666666666",
				}),
			},
		}
		must.NoError(t, err)
		must.Eq(t, want, have)
	})

	t.Run("multiple files with different stages", func(t *testing.T) {
		t.Parallel()
		give := `
			100755 1111111111111111111111111111111111111111 1	file-1
			100755 2222222222222222222222222222222222222222 2	file-1
			100755 3333333333333333333333333333333333333333 1	file-2
			100755 4444444444444444444444444444444444444444 3	file-2`
		have, err := git.ParseLsFilesUnmergedOutput(give)
		want := []git.FileConflict{
			{
				BaseChange: Some(git.Blob{
					FilePath:   "file-1",
					Permission: "100755",
					SHA:        "1111111111111111111111111111111111111111",
				}),
				CurrentBranchChange: Some(git.Blob{
					FilePath:   "file-1",
					Permission: "100755",
					SHA:        "2222222222222222222222222222222222222222",
				}),
				IncomingChange: None[git.Blob](),
			},
			{
				BaseChange: Some(git.Blob{
					FilePath:   "file-2",
					Permission: "100755",
					SHA:        "3333333333333333333333333333333333333333",
				}),
				CurrentBranchChange: None[git.Blob](),
				IncomingChange: Some(git.Blob{
					FilePath:   "file-2",
					Permission: "100755",
					SHA:        "4444444444444444444444444444444444444444",
				}),
			},
		}
		must.NoError(t, err)
		must.Eq(t, want, have)
	})
}
