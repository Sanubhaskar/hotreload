package main

import (
	"flag"
	"log/slog"
	"os"
        "os/exec"
        "strings"
        "path/filepath"
	"github.com/fsnotify/fsnotify"
)
var serverCmd *exec.Cmd
func buildProject(buildCommand string, logger *slog.Logger) bool {
	logger.Info("building project")
	cmd := exec.Command("sh", "-c", buildCommand)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		logger.Error("build failed", "error", err)
		return false
	}
	logger.Info("build successful")
	return true
}
func startServer(runCommand string, logger *slog.Logger) {
	logger.Info("starting server")
	serverCmd = exec.Command("sh", "-c", runCommand)
	serverCmd.Stdout = os.Stdout
	serverCmd.Stderr = os.Stderr
	err := serverCmd.Start()
	if err != nil {
		logger.Error("failed to start server", "error", err)
	}
}
func stopServer(logger *slog.Logger) {
	if serverCmd != nil && serverCmd.Process != nil {
		logger.Info("stopping server")
		err := serverCmd.Process.Kill()
		if err != nil {
			logger.Error("failed to stop server", "error", err)
		}
	}
}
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
	err = filepath.Walk(*root, func(path string, info os.FileInfo, err error) error {
	if err != nil {
		return err
	}
	// ignore .git directory
	if info.IsDir() && info.Name() == ".git" {
		return filepath.SkipDir
	}
	if info.IsDir() {
		logger.Info("watching directory", "path", path)
		return watcher.Add(path)
	}
	return nil
})
	if err != nil {
		logger.Error("failed to watch folder", "error", err)
		return
	}
	logger.Info("watching directory", "path", *root)
	if buildProject(*build, logger) {
	startServer(*run, logger)
	}
	for {
		select {
		case event := <-watcher.Events:

    // only react to write or create
    if event.Op&(fsnotify.Write|fsnotify.Create) == 0 {
        continue
    }

    // ignore git activity
    if strings.Contains(event.Name, ".git") {
        continue
    }

    // ignore go build temporary files
    if strings.Contains(event.Name, "server-go-tmp") {
        continue
    }

    // ignore the compiled binary
    if event.Name == "./server" {
        continue
    }

    logger.Info("file event detected",
        "file", event.Name,
        "type", event.Op)

    stopServer(logger)

    success := buildProject(*build, logger)

    if success {
        startServer(*run, logger)
    }
		case err := <-watcher.Errors:
			logger.Error("watcher error", "error", err)
		}
	}
}
