package main

import (
	"flag"
	"log/slog"
	"os"

	"github.com/fsnotify/fsnotify"
)

func main() {

	root := flag.String("root", ".", "project root directory")
	build := flag.String("build", "", "build command")
	run := flag.String("exec", "", "run command")

	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	logger.Info("hotreload started",
		"root", *root,
		"build", *build,
		"exec", *run,
	)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		logger.Error("failed to create watcher", "error", err)
		return
	}
	defer watcher.Close()

	err = watcher.Add(*root)
	if err != nil {
		logger.Error("failed to watch folder", "error", err)
		return
	}

	logger.Info("watching directory", "path", *root)

	for {
		select {

		case event := <-watcher.Events:
			logger.Info("file event detected",
				"file", event.Name,
				"type", event.Op)

		case err := <-watcher.Errors:
			logger.Error("watcher error", "error", err)
		}
	}
}
