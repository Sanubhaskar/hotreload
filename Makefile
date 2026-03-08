run:
	go run main.go --root . --build "go build -o server ./testserver" --exec "./server"

build:
	go build -o hotreload main.go

clean:
	rm -f server hotreload
