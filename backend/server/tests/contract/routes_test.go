// Package contract keeps ../../api/openapi.yaml and the server's routes the same, in both directions.
package contract

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// These routes are not JSON operations, so the contract leaves them out.
var undocumented = map[string]bool{"GET /": true, "GET /metrics": true}

var (
	methods    = map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true, "head": true, "options": true}
	parameters = regexp.MustCompile(`\{[^/{}]+\}|:[^/]+`)
)

func TestContractDescribesEveryRoute(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "api", "openapi.yaml"))
	if os.IsNotExist(err) {
		t.Skip("no ../api/openapi.yaml: this server has no shared contract")
	}
	require.NoError(t, err)
	var contract struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &contract))

	// A value is the permission the operation needs, or empty.
	declared := map[string]string{}
	for path, item := range contract.Paths {
		for method, node := range item {
			if !methods[method] {
				continue
			}
			var operation struct {
				Permission string `yaml:"x-required-permission"`
			}
			require.NoError(t, node.Decode(&operation))
			declared[key(method, path)] = operation.Permission
		}
	}
	require.NotEmpty(t, declared)

	var starters struct {
		Starters []struct{ Name, Mode string } `json:"starters"`
	}
	list(t, &starters, "", "starter:list", "--format=json")
	var optional []string
	for _, starter := range starters.Starters {
		if starter.Mode == "optional" {
			optional = append(optional, starter.Name)
		}
	}
	var catalog struct {
		Routes []struct {
			Method     string `json:"method"`
			Path       string `json:"path"`
			Permission string `json:"required_permission"`
		} `json:"routes"`
	}
	list(t, &catalog, strings.Join(optional, ","), "route:list", "--format=json")

	served := map[string]string{}
	for _, route := range catalog.Routes {
		if name := key(route.Method, route.Path); !undocumented[name] {
			served[name] = route.Permission
		}
	}
	require.Empty(t, missing(declared, served), "in openapi.yaml, but the server has no such route")
	require.Empty(t, missing(served, declared), "the server has the route, but openapi.yaml does not")
	require.Equal(t, declared, served, "x-required-permission differs from the permission of the route")
}

func key(method, path string) string {
	return strings.ToUpper(method) + " " + parameters.ReplaceAllString(path, "{}")
}

func missing(from, in map[string]string) []string {
	var names []string
	for name := range from {
		if _, ok := in[name]; !ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// list runs a command of the server with every optional module on. The keys only satisfy the
// configuration checks: nothing is served or stored.
func list(t *testing.T, into any, starters string, arguments ...string) {
	t.Helper()
	command := exec.Command("go", append([]string{"run", "./cmd/cli"}, arguments...)...)
	command.Dir = filepath.Join("..", "..")
	command.Env = append(os.Environ(),
		"FASTBLOOD_IGNORE_ENV_FILES=true", "APP_ENV=development", "AI_ENABLED=false", "DB_ENABLED=false",
		"OPTIONAL_STARTERS="+starters, "OPERATOR_ALLOWED_ORIGINS=http://127.0.0.1:4173",
		"OBJECT_STORAGE_LOCAL_ROOT="+t.TempDir(),
		"WEBHOOK_ENCRYPTION_KEY=only-for-listing-routes-0123456789abcdef",
		"ASSET_TRANSFER_SIGNING_KEY=only-for-listing-routes-0123456789abcdef")
	output, err := command.Output()
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(output, into))
}
