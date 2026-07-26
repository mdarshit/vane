package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/mdarshit/vane/internal/app"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := app.New(os.Stdout, os.Stderr, app.BuildInfo{Version: version, Commit: commit, Date: date})
	os.Exit(a.Run(ctx, os.Args[1:]))
}
