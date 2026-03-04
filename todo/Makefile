export GOWORK=off

wasm:
	GOOS=js GOARCH=wasm go build -o static/cbs.wasm ./cmd/wasm

wasm-exec:
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" static/wasm_exec.js

build: wasm wasm-exec

run: build
	go run .

clean:
	rm -f static/cbs.wasm static/wasm_exec.js
