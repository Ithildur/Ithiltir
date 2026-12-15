// Command migrate-legacy upgrades a pre-0013 Dash database to the baseline.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"dash/db/legacy"
	"dash/internal/config"
	"dash/internal/infra"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: DASH_HOME=<existing installation> migrate-legacy [options]")
		flag.PrintDefaults()
	}
	path := flag.String("config", "", "path to the existing Dash configuration")
	flag.Parse()
	if err := run(context.Background(), *path); err != nil {
		fmt.Fprintln(os.Stderr, "migrate-legacy:", err)
		os.Exit(1)
	}
	fmt.Println("Schema 0013 ready. Keep DASH_HOME unchanged and use the new package's bin/dash update (managed) or bin/dash migrate (manual).")
}

func run(ctx context.Context, path string) error {
	if strings.TrimSpace(os.Getenv("DASH_HOME")) == "" {
		return errors.New("set DASH_HOME to the existing Dash installation directory before migrating notification credentials")
	}
	cfg, err := config.LoadForMigrate(path)
	if err != nil {
		return err
	}
	keyPath, err := config.NotifyConfigKeyPath()
	if err != nil {
		return err
	}
	db, err := infra.NewGORMTimescale(ctx, cfg.Database)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	return legacy.Run(ctx, sqlDB, keyPath)
}
