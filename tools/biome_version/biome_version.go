// Synchronizes the schema version in biome.json with the Biome version defined in run-that-app.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// BiomeVersion is a version of the Biome tool, for example "2.6.10".
type BiomeVersion string

func (self BiomeVersion) String() string {
	return string(self)
}

const (
	biomeAppName      = "biome"
	biomeJSONPath     = "biome.json"
	runThatAppPath    = "run-that-app"
	systemVersionHead = "system"
)

// matches the schema URL in biome.json, for example "$schema": "https://biomejs.dev/schemas/2.6.10/schema.json"
var biomeSchemaRE = regexp.MustCompile(`("\$schema"[ \t]*:[ \t]*"https://biomejs\.dev/schemas/)[^/"]*(/schema\.json")`)

// ParseBiomeVersion provides the Biome version defined in the given content of a run-that-app file.
// If the entry lists several versions, this provides the first one that isn't a "system@..." version.
func ParseBiomeVersion(runThatAppContent string) (BiomeVersion, error) {
	for line := range strings.Lines(runThatAppContent) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != biomeAppName {
			continue
		}
		for _, version := range fields[1:] {
			if !strings.HasPrefix(version, systemVersionHead) {
				return BiomeVersion(version), nil
			}
		}
		return "", errors.New("no Biome version found in the biome entry")
	}
	return "", errors.New("no biome entry found")
}

// SyncBiomeVersion updates biome.json in the given root folder to the Biome version defined in its run-that-app file.
func SyncBiomeVersion(rootDir string) error {
	runThatAppFilePath := filepath.Join(rootDir, runThatAppPath)
	runThatAppContent, err := os.ReadFile(runThatAppFilePath)
	if err != nil {
		return err
	}
	biomeVersion, err := ParseBiomeVersion(string(runThatAppContent))
	if err != nil {
		return fmt.Errorf("%s: %w", runThatAppFilePath, err)
	}
	biomeJSONFilePath := filepath.Join(rootDir, biomeJSONPath)
	fileInfo, err := os.Stat(biomeJSONFilePath)
	if err != nil {
		return err
	}
	oldContent, err := os.ReadFile(biomeJSONFilePath)
	if err != nil {
		return err
	}
	newContent, err := UpdateBiomeJSON(string(oldContent), biomeVersion)
	if err != nil {
		return fmt.Errorf("%s: %w", biomeJSONFilePath, err)
	}
	if newContent == string(oldContent) {
		return nil
	}
	fmt.Printf("updated %s to Biome version %s\n", biomeJSONFilePath, biomeVersion)
	return os.WriteFile(biomeJSONFilePath, []byte(newContent), fileInfo.Mode().Perm())
}

// UpdateBiomeJSON updates the schema version in the given biome.json content to the given Biome version.
func UpdateBiomeJSON(content string, biomeVersion BiomeVersion) (string, error) {
	if !biomeSchemaRE.MatchString(content) {
		return content, errors.New("no Biome schema URL found")
	}
	return biomeSchemaRE.ReplaceAllString(content, "${1}"+biomeVersion.String()+"${2}"), nil
}

func main() {
	err := SyncBiomeVersion(".")
	if err != nil {
		fmt.Printf("ERROR: %s\n", err)
		os.Exit(1)
	}
}
