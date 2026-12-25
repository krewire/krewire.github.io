package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/krewire/krewire.github.io/site/app"
	kapp "pkg.krewire.com/go/app"
)

func main() {
	buildOnly := flag.Bool("build", false, "build static site artifacts into .krewire/build and exit")
	root := flag.String("root", ".", "path to krewire.github.io site root")
	flag.Parse()

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		log.Fatal(err)
	}

	if *buildOnly {
		outDir := filepath.Join(absRoot, ".krewire", "build")
		written, err := kapp.BuildSite(absRoot, outDir)
		if err != nil {
			log.Fatalf("build site: %v", err)
		}
		application, err := app.New(absRoot)
		if err == nil {
			application.Banner(os.Stdout, "Built open-source portal via pkg.krewire.com/go/app")
		}
		log.Printf("krewire.github.io: built %d files into %s", len(written), outDir)
		return
	}

	application, err := app.New(absRoot)
	if err != nil {
		log.Fatalf("init krewire.github.io: %v", err)
	}
	application.Banner(os.Stdout, "Serving krewire.github.io on pkg.krewire.com/go/app (Libraries + TUI + UI + Test)")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := application.Run(ctx); err != nil {
		log.Fatalf("run krewire.github.io: %v", err)
	}
}
