//go:build desktop

package main

import (
	"context"
	"fmt"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/crypt"

	"app/internal/datadir"
	"app/public"
)

// Set by scripts/build.sh...
var appName = "makkas"

func prepare(options *laravel.Options) error {
	dir, err := datadir.Locate()
	if err != nil {
		return err
	}
	if err := datadir.Prepare(dir, public.Files, appName, crypt.GenerateKey(crypt.AES256CBC)); err != nil {
		return fmt.Errorf("prepare data directory %s: %w", dir, err)
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}

	options.Env = config.ReadEnv(dir)
	// Started inside a Go module, the framework would otherwise export that module's .env over these...
	if err := options.Env.Export(); err != nil {
		return err
	}
	options.Configure = func(cfg *config.Config, _ *config.Env) {
		cfg.App.BasePath = dir
	}

	if !startedToServe() {
		return nil
	}

	return migrate(*options)
}

func startedToServe() bool {
	return len(os.Args) == 1
}

func migrate(options laravel.Options) error {
	app, err := laravel.New(options)
	if err != nil {
		return err
	}
	defer app.Close()

	return app.Call(context.Background(), console.New(nil, os.Stdout, os.Stderr), "migrate", "--force")
}
