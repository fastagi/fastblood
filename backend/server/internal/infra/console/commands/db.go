package commands

import (
	"slices"

	"app.local/server/internal/bootstrap"
	"app.local/server/internal/infra/config"
	"app.local/server/internal/infra/console"
	"app.local/server/internal/infra/database"
	"app.local/server/internal/starter"
)

// DBSeedCommand runs database seeders
type DBSeedCommand struct {
	output *console.Output
}

func NewDBSeedCommand() *DBSeedCommand {
	return &DBSeedCommand{output: console.NewOutput()}
}

func (c *DBSeedCommand) Name() string        { return "db:seed" }
func (c *DBSeedCommand) Description() string { return "Run database seeders" }
func (c *DBSeedCommand) Usage() string       { return "db:seed" }

func (c *DBSeedCommand) Run(args []string) error {
	c.output.Info("Running database seeders...")

	// Load config
	cfg, err := config.Load()
	if err != nil {
		c.output.Error("Failed to load config: %v", err)
		return err
	}
	if validationErr := starter.ValidateConfig(cfg); validationErr != nil {
		c.output.Error("Failed to resolve starter configuration: %v", validationErr)
		return validationErr
	}

	// The seeders of this repository create accounts with a known password.
	if guardErr := requireProductionForce(cfg, slices.Contains(args, "--force"), "seed the database"); guardErr != nil {
		return guardErr
	}

	// Connect to DB
	db, err := database.NewDB(cfg)
	if err != nil {
		c.output.Error("Failed to connect to database: %v", err)
		return err
	}
	if db == nil {
		c.output.Warning("Database is disabled in config")
		return nil
	}

	// Execute seeders
	if err := bootstrap.RunConfiguredSeeders(db, cfg); err != nil {
		c.output.Error("Seeding failed: %v", err)
		return err
	}

	c.output.Success("Seeders completed")
	return nil
}
