# HotReload

HotReload is a CLI tool written in Go that automatically rebuilds and restarts a server whenever source files change.

## Usage

Run the hot reload tool with:

hotreload --root <project-folder> --build "<build-command>" --exec "<run-command>"

Example:

go run main.go \
--root . \
--build "go build -o server ./testserver" \
--exec "./server"

## Features

- Watches project directory and subdirectories for file changes
- Automatically rebuilds the project
- Restarts the server after successful build
- Streams server logs in real time
- Ignores unnecessary files such as `.git` and temporary editor files

## Demo Server

The repository includes a sample server located in `testserver/` that can be used to demonstrate the hot reload functionality.
