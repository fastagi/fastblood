package main

import (
	"log"

	"app.local/server/internal/bootstrap"
	"app.local/server/internal/infra/config"
	"app.local/server/internal/infra/preflight"
	"app.local/server/internal/starter"
	"app.local/server/internal/wiring"
)

func main() {
	// 1. Load and validate the process configuration snapshot.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	if validationErr := starter.ValidateConfig(cfg); validationErr != nil {
		log.Fatalf("Failed to resolve starter configuration: %v", validationErr)
	}
	if loggerErr := bootstrap.InitLogger(cfg); loggerErr != nil {
		log.Fatalf("Failed to initialize logger: %v", loggerErr)
	}

	// 2. Initialize the application with that same snapshot.
	application, err := wiring.InitApplicationWithConfig(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// 3. Create the HTTP kernel; assembly validation lists every problem and stops before listening.
	kernel, problems := bootstrap.BuildHttpKernel(application)
	if err := preflight.AsError(problems); err != nil {
		log.Fatalf("Refusing to start: %v", err)
	}
	kernel.Handle()
}
