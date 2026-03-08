package main

import (
	"flag"
	"log/slog"
	"os"
        "os/exec"
        "strings"
        "path/filepath"
        "time"
	"github.com/fsnotify/fsnotify"
)
var serverCmd *exec.Cmd
var lastStartTime := time.Now()
var minRuntime := 2 * time.Second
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
	lastStartTime = time.Now()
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
	var debounceTimer *time.Timer
        debounceDuration := 500 * time.Millisecond
	for {
		select {
		case event := <-watcher.Events:

	if event.Op&(fsnotify.Write|fsnotify.Create) == 0 {
		continue
	}

	if strings.Contains(event.Name, ".git") {
		continue
	}

	if strings.Contains(event.Name, ".swp") {
		continue
	}

	if strings.Contains(event.Name, "server-go-tmp") {
		continue
	}

	if strings.HasSuffix(event.Name, "server") {
		continue
	}
	// if a new directory is created, start watching it
        if event.Op&fsnotify.Create != 0 {
	info, err := os.Stat(event.Name)
	if err == nil && info.IsDir() {
		logger.Info("new directory detected, adding watcher", "path", event.Name)
		watcher.Add(event.Name)
	}
}
	logger.Info("file event detected",
		"file", event.Name,
		"type", event.Op)

	// debounce logic
	if debounceTimer != nil {
		debounceTimer.Stop()
	}

	debounceTimer = time.AfterFunc(debounceDuration, func() {
		stopServer(logger)

		success := buildProject(*build, logger)

		if success {
		if time.Since(lastStartTime) < minRuntime {
	logger.Warn("server exited too quickly, delaying restart")
	time.Sleep(2 * time.Second)
}
			startServer(*run, logger)
		}
	})
		case err := <-watcher.Errors:
			logger.Error("watcher error", "error", err)
		}
	}
}
