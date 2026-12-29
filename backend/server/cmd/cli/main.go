package main

import (
	"os"
	"strings"

	"app.local/server/internal/bootstrap/operatorcommands"
	"app.local/server/internal/infra/console"
	"app.local/server/internal/infra/console/commands"
)

const Version = "1.0.0"

func main() {
	// Parse global flags before anything else
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if strings.HasPrefix(arg, "--env=") {
			os.Setenv("APP_ENV", strings.TrimPrefix(arg, "--env="))
		} else if arg == "--env" && i+1 < len(os.Args) {
			os.Setenv("APP_ENV", os.Args[i+1])
		} else if strings.HasPrefix(arg, "--env-file=") {
			os.Setenv("FASTBLOOD_ENV_FILE", strings.TrimPrefix(arg, "--env-file="))
		} else if arg == "--env-file" && i+1 < len(os.Args) {
			os.Setenv("FASTBLOOD_ENV_FILE", os.Args[i+1])
		}
	}

	// Initialize Console Application
	cli := console.New("app", Version)

	// Register command manifests
	manifests := append(commands.DefaultManifests(Version), operatorcommands.Manifest())
	commands.RegisterManifests(cli, manifests...)

	// Handle Command
	if err := cli.Run(os.Args); err != nil {
		os.Exit(1)
	}
}
