package commands

import (
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// slotMarker starts the comment that marks where make:module adds a line, for example
// `// fastblood:slot api.starter.names`.
const slotMarker = "// fastblood:slot "

const (
	startersFile = "internal/infra/config/starters.go"
	defaultsFile = "internal/starter/defaults.go"
)

// contractFile is the HTTP contract, seen from the server directory.
var contractFile = filepath.Join("..", "api", "openapi.yaml")

// wireOptionalStarter registers a generated module where the server assembles its starters. Nothing
// is written when a marker is missing.
func wireOptionalStarter(data map[string]string) ([]string, error) {
	module, err := modulePath()
	if err != nil {
		return nil, err
	}
	name, dir, constant, handler := data["PackageName"], data["Package"], data["StarterConst"], data["ModelName"]
	importLine := `"` + module + "/internal/modules/" + dir + `"`
	if name != dir {
		importLine = name + " " + importLine // the package name differs from its directory
	}
	edits := map[string][][2]string{
		startersFile: {
			{"api.starter.constants", constant + ` = "` + name + `"`},
			{"api.starter.names", constant + ","},
		},
		defaultsFile: {
			{"api.starter.imports", importLine},
			{"api.starter.providers", name + ".ProviderSet,"},
			{"api.starter.handlers", handler + " *" + name + ".Handler"},
			{"api.starter.manifests", name + ".NewStarterManifest(h." + handler + "),"},
		},
	}
	files := []string{startersFile, defaultsFile}
	updated := map[string][]byte{}
	for _, file := range files {
		raw, readErr := os.ReadFile(filepath.FromSlash(file))
		if readErr != nil {
			return nil, readErr
		}
		text := string(raw)
		for _, edit := range edits[file] {
			marker := slotMarker + edit[0] + "\n"
			if strings.Count(text, marker) != 1 {
				return nil, fmt.Errorf("%s must have exactly one line %q", file, strings.TrimSpace(marker))
			}
			text = strings.Replace(text, marker, edit[1]+"\n"+marker, 1)
		}
		if updated[file], err = format.Source([]byte(text)); err != nil {
			return nil, fmt.Errorf("%s does not compile after the edit: %w", file, err)
		}
	}
	for _, file := range files {
		if err := os.WriteFile(filepath.FromSlash(file), updated[file], 0o644); err != nil {
			return nil, err
		}
	}
	return files, nil
}

func modulePath() (string, error) {
	raw, err := os.ReadFile("go.mod")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if module, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(module), nil
		}
	}
	return "", errors.New("go.mod declares no module")
}

type contract struct {
	Tags []struct {
		Name string `yaml:"name"`
	} `yaml:"tags"`
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Parameters map[string]any `yaml:"parameters"`
		Schemas    map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

// names lists what a contract declares, one entry per name.
func (c contract) names() []string {
	var names []string
	for _, tag := range c.Tags {
		names = append(names, "tag "+tag.Name)
	}
	for path := range c.Paths {
		names = append(names, "path "+path)
	}
	for name := range c.Components.Parameters {
		names = append(names, "parameter "+name)
	}
	for name := range c.Components.Schemas {
		names = append(names, "schema "+name)
	}
	return names
}

// mergeContract adds a module's operations to the contract as text, so the rest of the file keeps
// its formatting. It refuses a name that is already there.
func mergeContract(source, fragment string) (string, error) {
	var before, added, after contract
	if err := yaml.Unmarshal([]byte(source), &before); err != nil {
		return "", err
	}
	if err := yaml.Unmarshal([]byte(fragment), &added); err != nil {
		return "", err
	}
	known := map[string]bool{}
	for _, name := range before.names() {
		known[name] = true
	}
	for _, name := range added.names() {
		if known[name] {
			return "", fmt.Errorf("the contract already has %s", name)
		}
	}
	merged := strings.TrimRight(source, "\n") + "\n"
	for _, step := range []struct{ section, before string }{
		{"tags:", "\npaths:\n"},
		{"paths:", "\ncomponents:\n"},
		{"  parameters:", "\n  responses:\n"},
	} {
		body := sectionBody(fragment, step.section)
		if body == "" {
			continue
		}
		if strings.Count(merged, step.before) != 1 {
			return "", fmt.Errorf("the contract must have one %q section", strings.TrimSpace(step.before))
		}
		merged = strings.Replace(merged, step.before, "\n"+body+step.before[1:], 1)
	}
	merged += sectionBody(fragment, "  schemas:")
	if err := yaml.Unmarshal([]byte(merged), &after); err != nil {
		return "", fmt.Errorf("the merged contract is not valid: %w", err)
	}
	if len(after.names()) != len(before.names())+len(added.names()) {
		return "", errors.New("the contract's sections are not in the expected order: tags, paths, components with schemas last")
	}
	return merged, nil
}

// sectionBody returns the lines below a header line that are indented deeper than it.
func sectionBody(text, header string) string {
	start := regexp.MustCompile("(?m)^" + regexp.QuoteMeta(header) + "\n").FindStringIndex(text)
	if start == nil {
		return ""
	}
	depth := len(header) - len(strings.TrimLeft(header, " "))
	var body strings.Builder
	for _, line := range strings.SplitAfter(text[start[1]:], "\n") {
		if strings.TrimSpace(line) != "" && len(line)-len(strings.TrimLeft(line, " ")) <= depth {
			break
		}
		body.WriteString(line)
	}
	return body.String()
}
