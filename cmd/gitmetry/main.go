// Command gitmetry is a Repository Intelligence CLI. It analyzes GitHub
// repositories and exports metrics to CSV and JSON.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := &App{ctx: ctx}
	if err := app.Run(os.Args[1:]); err != nil {
		terminate(err)
	}
}

// terminate prints an error and exits with a non-zero code.
func terminate(err error) {
	uiError(err)
	os.Exit(1)
}
