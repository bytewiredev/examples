export GOWORK=off

.PHONY: build run clean

# Compile CBS WASM client
wasm:
	GOOS=js GOARCH=wasm go build -o static/bytewire.wasm ./cmd/wasm

# Copy Go's wasm_exec.js bootstrap
wasm-exec:
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" static/wasm_exec.js

build: wasm wasm-exec

run: build
	go run .

clean:
	rm -f static/bytewire.wasm static/wasm_exec.js
