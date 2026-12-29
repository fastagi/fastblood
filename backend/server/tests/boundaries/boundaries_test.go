// Package boundaries checks which package may import which. The reasons are in
// ../../docs/PACKAGE_BOUNDARIES.md.
package boundaries

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Modules meet through interfaces in internal/domain. These direct imports are the only exceptions;
// add one only with a reason beside it.
var allowed = map[string]string{
	"apikey":       "audit user",
	"asset":        "audit user",
	"feature":      "audit user",
	"notification": "audit user",
	"operator":     "audit feature notification organization setting user webhook",
	"organization": "audit user",
	"permission":   "audit organization",
	"setting":      "audit organization user",
	"usage":        "audit organization user",
	"user":         "audit",
	"webhook":      "audit organization",
}

func TestPackagesImportInOneDirection(t *testing.T) {
	root := filepath.Join("..", "..")
	list := func(arguments ...string) string {
		command := exec.Command("go", append([]string{"list"}, arguments...)...)
		command.Dir = root
		output, err := command.Output()
		require.NoError(t, err)
		return strings.TrimSpace(string(output))
	}
	module := list("-m") + "/"
	var wrong []string
	for _, line := range strings.Split(list("-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./..."), "\n") {
		fields := strings.Fields(line)
		from := strings.TrimPrefix(fields[0], module)
		for _, imported := range fields[1:] {
			if to, ours := strings.CutPrefix(imported, module); ours {
				if why := refuse(from, to); why != "" {
					wrong = append(wrong, from+" imports "+to+": "+why)
				}
			}
		}
	}
	require.Empty(t, wrong)
}

func refuse(from, to string) string {
	in := func(path string, roots ...string) bool {
		for _, root := range roots {
			if path == root || strings.HasPrefix(path, root+"/") {
				return true
			}
		}
		return false
	}
	testSupport := func(path string) bool {
		return in(path, "internal/capabilities", "pkg") && strings.HasSuffix(path, "test")
	}
	switch {
	case testSupport(to) && !testSupport(from) && from != "internal/infra/testing":
		return "only tests may use a test-support package"
	case in(from, "pkg") && in(to, "internal"):
		return "pkg must not import internal"
	case in(from, "internal/domain") && in(to, "pkg", "internal"):
		return "domain imports the standard library only"
	case in(from, "internal/capabilities") && in(to, "internal/domain", "internal/infra", "internal/modules"):
		return "capabilities must not know domain, infra or modules"
	case in(from, "internal/infra") && in(to, "internal/domain", "internal/modules"):
		return "infra must not know domain or modules"
	case in(from, "internal/modules") && in(to, "internal/modules"):
		a, b := strings.Split(from, "/")[2], strings.Split(to, "/")[2]
		if a != b && !strings.Contains(" "+allowed[a]+" ", " "+b+" ") {
			return "modules meet through interfaces in internal/domain"
		}
	}
	return ""
}

// One domain is one folder with flat files, so people and AI find a feature by its name.
func TestModulesAreFlatAndHaveADomainName(t *testing.T) {
	modules := filepath.Join("..", "..", "internal", "modules")
	entries, err := os.ReadDir(modules)
	require.NoError(t, err)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		require.NotContains(t, []string{"common", "shared", "misc", "utils", "helpers", "base"}, entry.Name(),
			"name a module after what it is about")
		inside, readErr := os.ReadDir(filepath.Join(modules, entry.Name()))
		require.NoError(t, readErr)
		for _, file := range inside {
			require.False(t, file.IsDir() && file.Name() != "testdata",
				"modules/%s/%s: a module has no folders; split files by a prefix instead", entry.Name(), file.Name())
		}
	}
}

func TestRefuseNamesEachRule(t *testing.T) {
	for _, pair := range [][2]string{
		{"pkg/errors", "internal/domain"},
		{"internal/domain", "pkg/errors"},
		{"internal/capabilities/ai", "internal/infra/config"},
		{"internal/infra/cache", "internal/domain"},
		{"internal/modules/user", "internal/modules/webhook"},
		{"internal/modules/user", "pkg/clocktest"},
	} {
		require.NotEmpty(t, refuse(pair[0], pair[1]), pair)
	}
	require.Empty(t, refuse("internal/modules/apikey", "internal/modules/user"))
	require.Empty(t, refuse("internal/modules/user", "internal/domain"))
}
