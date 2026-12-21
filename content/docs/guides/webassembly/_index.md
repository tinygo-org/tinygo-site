---
title: "WebAssembly"
weight: 2
description: >
  How to use TinyGo for WebAssembly in browsers (WASM) as well as for use on servers and other edge devices (WASI).
---

## Targets

| Target | Runs in |
|--------|---------|
| `wasm` | Browsers and Node.js, with `wasm_exec.js`. See [Using WASM]({{<ref "wasm.md">}}). |
| `wasip1` | WASI Preview 1 runtimes like wasmtime and wazero. See [Using WASI]({{<ref "wasi.md">}}). |
| `wasip2` | WASI Preview 2 component runtimes like wasmtime. |
| `wasm-unknown` | Any host. It has no WASI imports, no scheduler, and a GC that never frees memory. |

## What works

This describes TinyGo 0.45.

- **Goroutines** run on the Asyncify scheduler, the default for `wasm`, `wasip1`, and `wasip2`. All goroutines share one thread. `-scheduler=none` removes goroutine support and makes the binary smaller.
- **Garbage collection** uses the precise GC by default. For programs that run briefly and exit, like a request handler that gets a fresh instance per request, `-gc=leaking` is faster because it never collects.
- **`recover`** works with the Asyncify scheduler, including for runtime panics such as nil pointer dereferences and out of range indexes. It does not need the WebAssembly exception handling proposal. With `-scheduler=none`, add `-panic-unwind=explicit` to keep `recover` working. `-panic-unwind=none` turns unwinding off for smaller and faster code, and then a panic always exits the program.
- **Stack size** for goroutines is 64KB by default. Use `-stack-size` if a goroutine needs more, for example for deep recursion.
- **Binary size** is smallest with `-no-debug`, which drops debug information, and `-opt=z`. The default is `-opt=s`.

## Profiling

wasmtime can record a CPU profile of a WebAssembly program, and `wasmprof` from the TinyGo repository turns it into a [pprof](https://github.com/google/pprof) profile with function names and line numbers:

```shell
go install github.com/tinygo-org/tinygo/tools/wasmprof@v0.45.0
tinygo build -target=wasip1 -o prog.wasm .
wasmtime run --profile=guest,prof.json,1ms prog.wasm
wasmprof -o cpu.pprof prog.wasm prof.json
pprof -top cpu.pprof
```

Run `wasmprof` with the same wasmtime that recorded the profile. See the [wasmprof README](https://github.com/tinygo-org/tinygo/tree/release/tools/wasmprof) for other hosts and flags.
