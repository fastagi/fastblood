// Command dev is for this computer only. It brings its own PostgreSQL, so nothing else has to be
// installed: the first run downloads about 15 MB and keeps it.
//
//	go run ./cmd/dev          start the database, migrate it and serve the API
//	go run ./cmd/dev db       start only the database
//	go run ./cmd/dev test     run every test against a new, empty database
//	go run ./cmd/dev check    formatting, vet, architecture rules, then every test
//	go run ./cmd/dev add word make a feature, regenerate, and turn it on (--shared, --team)
//	go run ./cmd/dev sync     regenerate what is generated after a module or migration was added
package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"

	"app.local/server/pkg/env"
)

const (
	user     = "postgres"
	password = "postgres" // the database listens on this computer only
	database = "app"
	testDSN  = "FASTBLOOD_TEST_POSTGRES_DSN"
)

var errRoot = errors.New("PostgreSQL refuses to run as root: use an ordinary user, or set " + testDSN + " to a PostgreSQL that already runs")

func main() {
	verb, args := "serve", []string{}
	if len(os.Args) > 1 {
		verb, args = os.Args[1], os.Args[2:]
	}
	if err := run(verb, args); err != nil {
		fmt.Fprintln(os.Stderr, "dev:", err)
		os.Exit(1)
	}
}

func run(verb string, args []string) error {
	if _, err := os.Stat("go.mod"); err != nil {
		return errors.New("run this in the server folder")
	}
	switch verb {
	case "serve":
		return withDatabase(func(vars []string) error {
			return start(vars, append([]string{"go", "run", "./cmd/cli", "serve", "--migrate"}, args...)...)
		})
	case "db":
		return withDatabase(func(vars []string) error {
			fmt.Println("The database is running:", strings.Join(vars, " "))
			stop := make(chan os.Signal, 1)
			signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
			<-stop
			return nil
		})
	case "test":
		return withTestDatabase(func(vars []string) error { return test(vars, args) })
	case "check":
		if err := static(); err != nil {
			return err
		}
		return withTestDatabase(func(vars []string) error { return test(vars, args) })
	case "sync":
		return synchronize()
	case "add":
		return add(args)
	default:
		return fmt.Errorf("unknown command %q: use add, db, test, check, sync, or nothing to serve", verb)
	}
}

// withDatabase keeps its data in .data, so it is there again the next time.
func withDatabase(use func(vars []string) error) error {
	if err := env.Load(); err != nil {
		return err
	}
	data, err := filepath.Abs(".data")
	if err != nil {
		return err
	}
	port, err := databasePort()
	if err != nil {
		return err
	}
	stop, err := startPostgres(filepath.Join(data, "postgres"), port)
	if err != nil {
		return err
	}
	return errors.Join(use([]string{
		"DB_HOST=127.0.0.1", "DB_PORT=" + strconv.Itoa(port), "DB_USERNAME=" + user,
		"DB_PASSWORD=" + password, "DB_NAME=" + database, "DB_SSLMODE=disable",
	}), stop())
}

func databasePort() (int, error) {
	text := env.Get("DB_PORT", "15432")
	port, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("DB_PORT %q is not a number", text)
	}
	return port, nil
}

func withTestDatabase(use func(vars []string) error) error {
	if os.Getenv(testDSN) != "" {
		return use(nil) // for example a PostgreSQL that CI already runs
	}
	directory, err := os.MkdirTemp("", "app-test-postgres-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(directory) }()
	port, err := freePort()
	if err != nil {
		return err
	}
	stop, err := startPostgres(directory, port)
	if err != nil {
		return err
	}
	dsn := fmt.Sprintf("postgres://%s:%s@127.0.0.1:%d/%s?sslmode=disable", user, password, port, database)
	return errors.Join(use([]string{testDSN + "=" + dsn}), stop())
}

func startPostgres(directory string, port int) (func() error, error) {
	if os.Geteuid() == 0 {
		return nil, errRoot
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, err
	}
	postgres := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V16).
		Port(uint32(port)). // #nosec G115 -- a port number
		Username(user).Password(password).Database(database).Encoding("UTF8").Locale("C").
		RuntimePath(filepath.Join(directory, "runtime")).
		DataPath(filepath.Join(directory, "data")).
		StartParameters(map[string]string{"listen_addresses": "127.0.0.1", "max_connections": "300"}).
		StartTimeout(time.Minute).
		Logger(io.Discard))
	if err := postgres.Start(); err != nil {
		return nil, fmt.Errorf("start PostgreSQL on port %d: %w", port, err)
	}
	return postgres.Stop, nil
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = listener.Close() }()
	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return 0, errors.New("no TCP address")
	}
	return address.Port, nil
}

func test(vars, packages []string) error {
	if len(packages) == 0 {
		packages = []string{"./..."}
	}
	return start(vars, append([]string{"go", "test"}, packages...)...)
}

// static runs what needs no database.
func static() error {
	unformatted, err := exec.Command("gofmt", "-l", ".").Output()
	if err != nil {
		return fmt.Errorf("gofmt: %w", err)
	}
	if len(unformatted) > 0 {
		return fmt.Errorf("run gofmt -w on:\n%s", unformatted)
	}
	if err := start(nil, "go", "vet", "./..."); err != nil {
		return err
	}
	if err := start(nil, "go", "run", "./cmd/tools/archlint",
		"-orgscope.baseline=cmd/tools/archlint/orgscope/baseline.txt", "./internal/modules/..."); err != nil {
		return err
	}
	return nil
}

// add makes a feature and turns it on: what make:module, sync and starter:enable do one by one.
func add(args []string) error {
	name, scope := "", "--scope=user"
	for _, argument := range args {
		switch {
		case argument == "--shared":
			scope = ""
		case argument == "--team":
			scope = "--scope=organization"
		case strings.HasPrefix(argument, "-") || name != "":
			return fmt.Errorf("unexpected %q: use add <name> [--shared|--team]", argument)
		default:
			name = argument
		}
	}
	if name == "" {
		return errors.New("name the feature: add word")
	}
	if os.Geteuid() == 0 && os.Getenv(testDSN) == "" {
		// Said now, because half a feature is worse than none.
		return errRoot
	}
	words := []string{"go", "run", "./cmd/cli", "make:module", name, "--no-steps"}
	starters := []string{strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(name))}
	if scope != "" {
		words = append(words, scope)
	}
	if scope == "--scope=organization" {
		starters = append([]string{"organization"}, starters...)
	}
	if err := start(nil, words...); err != nil {
		return err
	}
	if err := synchronize(); err != nil {
		return err
	}
	if err := start(nil, append([]string{"go", "run", "./cmd/cli", "starter:enable"}, starters...)...); err != nil {
		return err
	}
	fmt.Println("\nReady: serve again and the routes are there. See them in ../api/openapi.yaml.")
	fmt.Println("It has one field, `name`. To add others, follow docs/ADDING_MODULE.md, \"Fields\".")
	return nil
}

func synchronize() error {
	wire := exec.Command("go", "tool", "wire")
	wire.Dir = filepath.Join("internal", "wiring")
	if output, err := wire.CombinedOutput(); err != nil {
		return fmt.Errorf("wire: %w\n%s", err, output)
	}
	if err := start([]string{"FASTBLOOD_UPDATE_STARTER_CATALOG=1"}, "go", "test", "-count=1",
		"-run", "^TestModulesReadmeStarterCatalogIsGenerated$", "./internal/infra/console/commands"); err != nil {
		return err
	}
	return withTestDatabase(func(vars []string) error {
		return start(append(vars, "FASTBLOOD_UPDATE_GOLDEN_SCHEMA=1"), "go", "test", "-count=1",
			"-run", "^TestMigrationsProduceGoldenSchema$", "./database/migrations")
	})
}

// start runs a program with its output on the terminal. Ctrl+C reaches the program itself, which
// then ends in its own way.
func start(vars []string, words ...string) error {
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(interrupts)
	command := exec.Command(words[0], words[1:]...) // #nosec G204 -- fixed commands of this tool
	command.Env = append(os.Environ(), vars...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		return err
	}
	stopped := false
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	for {
		select {
		case err := <-done:
			if err != nil && !stopped {
				return fmt.Errorf("%s: %w", strings.Join(words[:min(len(words), 3)], " "), err)
			}
			return nil
		case received := <-interrupts:
			stopped = true
			if received == syscall.SIGTERM {
				_ = command.Process.Signal(syscall.SIGTERM)
			}
		}
	}
}
