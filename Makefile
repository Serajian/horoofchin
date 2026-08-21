GOROOT := $(shell go env GOROOT)

.PHONY: all wasm serve test cli clean

all: wasm

## wasm: build the WebAssembly bundle into docs/
wasm:
	GOOS=js GOARCH=wasm go build -o docs/main.wasm ./wasm/
	cp "$(GOROOT)/lib/wasm/wasm_exec.js" docs/wasm_exec.js
	@echo "built docs/main.wasm ($$(du -h docs/main.wasm | cut -f1))"

## serve: build and serve docs/ locally on :8080
serve: wasm
	@echo "http://localhost:8080"
	@cd docs && python3 -m http.server 8080

## test: run the Go test suite
test:
	go test ./...

## cli: run the terminal version
cli:
	go run .

clean:
	rm -f docs/main.wasm docs/wasm_exec.js
