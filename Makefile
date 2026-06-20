APP_NAME := php-lsp

run:
	go run ./cmd

build:
	mkdir -p build
	go build -o build/$(APP_NAME) ./cmd

clean:
	rm -rf build
