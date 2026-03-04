//go:build js && wasm

// WASM entry point — calls into the Bytewire WASM client.
package main

import "github.com/bytewiredev/bytewire/pkg/wasm"

func main() {
	wasm.Start()
}
