package main_test

import (
	"os"
	"path/filepath"
	"testing"

	biomeVersion "github.com/git-town/git-town/tools/biome_version"
	"github.com/shoenig/test/must"
)

func TestBiomeVersion(t *testing.T) {
	t.Parallel()

	t.Run("ParseBiomeVersion", func(t *testing.T) {
		t.Parallel()
		t.Run("biome entry with a single version", func(t *testing.T) {
			t.Parallel()
			give := "# more info at https://github.com/kevgo/run-that-app\n\nactionlint 1.7.12\nbiome 2.6.10\nconc 0.11.0\n"
			have, err := biomeVersion.ParseBiomeVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "2.6.10", have)
		})
		t.Run("biome entry with system version", func(t *testing.T) {
			t.Parallel()
			give := "biome system@* 2.6.10 2.5.0\n"
			have, err := biomeVersion.ParseBiomeVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "2.6.10", have)
		})
		t.Run("CRLF line endings", func(t *testing.T) {
			t.Parallel()
			give := "actionlint 1.7.12\r\nbiome 2.6.10\r\nconc 0.11.0\r\n"
			have, err := biomeVersion.ParseBiomeVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "2.6.10", have)
		})
		t.Run("ignores apps whose name starts with biome", func(t *testing.T) {
			t.Parallel()
			give := "biome-extra 1.0.0\nbiome 2.6.10\n"
			have, err := biomeVersion.ParseBiomeVersion(give)
			must.NoError(t, err)
			must.EqOp(t, "2.6.10", have)
		})
		t.Run("biome entry with only a system version", func(t *testing.T) {
			t.Parallel()
			_, err := biomeVersion.ParseBiomeVersion("biome system@*\n")
			must.Error(t, err)
		})
		t.Run("no biome entry", func(t *testing.T) {
			t.Parallel()
			_, err := biomeVersion.ParseBiomeVersion("actionlint 1.7.12\nconc 0.11.0\n")
			must.Error(t, err)
		})
	})

	t.Run("SyncBiomeVersion", func(t *testing.T) {
		t.Parallel()
		t.Run("outdated schema version", func(t *testing.T) {
			t.Parallel()
			rootDir := t.TempDir()
			writeFile(t, filepath.Join(rootDir, "run-that-app"), "actionlint 1.7.12\nbiome 2.6.10\n")
			writeFile(t, filepath.Join(rootDir, "biome.json"), "{\n  \"$schema\": \"https://biomejs.dev/schemas/2.5.0/schema.json\",\n  \"formatter\": {\n    \"indentStyle\": \"space\"\n  }\n}\n")
			err := biomeVersion.SyncBiomeVersion(rootDir)
			must.NoError(t, err)
			want := "{\n  \"$schema\": \"https://biomejs.dev/schemas/2.6.10/schema.json\",\n  \"formatter\": {\n    \"indentStyle\": \"space\"\n  }\n}\n"
			must.EqOp(t, want, readFile(t, filepath.Join(rootDir, "biome.json")))
		})
		t.Run("missing biome.json", func(t *testing.T) {
			t.Parallel()
			rootDir := t.TempDir()
			writeFile(t, filepath.Join(rootDir, "run-that-app"), "biome 2.6.10\n")
			err := biomeVersion.SyncBiomeVersion(rootDir)
			must.Error(t, err)
		})
	})

	t.Run("UpdateBiomeJSON", func(t *testing.T) {
		t.Parallel()
		t.Run("outdated version", func(t *testing.T) {
			t.Parallel()
			give := "{\n  \"$schema\": \"https://biomejs.dev/schemas/2.5.0/schema.json\",\n  \"formatter\": {}\n}\n"
			have, err := biomeVersion.UpdateBiomeJSON(give, "2.6.10")
			must.NoError(t, err)
			must.EqOp(t, "{\n  \"$schema\": \"https://biomejs.dev/schemas/2.6.10/schema.json\",\n  \"formatter\": {}\n}\n", have)
		})
		t.Run("current version", func(t *testing.T) {
			t.Parallel()
			give := "{\n  \"$schema\": \"https://biomejs.dev/schemas/2.6.10/schema.json\"\n}\n"
			have, err := biomeVersion.UpdateBiomeJSON(give, "2.6.10")
			must.NoError(t, err)
			must.EqOp(t, give, have)
		})
		t.Run("compact JSON", func(t *testing.T) {
			t.Parallel()
			give := `{"$schema":"https://biomejs.dev/schemas/2.5.0/schema.json"}`
			have, err := biomeVersion.UpdateBiomeJSON(give, "2.6.10")
			must.NoError(t, err)
			must.EqOp(t, `{"$schema":"https://biomejs.dev/schemas/2.6.10/schema.json"}`, have)
		})
		t.Run("no schema URL", func(t *testing.T) {
			t.Parallel()
			_, err := biomeVersion.UpdateBiomeJSON("{\n  \"formatter\": {}\n}\n", "2.6.10")
			must.Error(t, err)
		})
	})
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	must.NoError(t, err)
	return string(content)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	must.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}
