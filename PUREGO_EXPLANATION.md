# What purego is doing exactly

## The Problem: Calling C Functions from Go

When you want to call SDL3 C functions from Go, you need to:

1. **Load the dynamic library** (SDL3.dll on Windows, libSDL3.so on Linux, etc.)
2. **Find function addresses** in the loaded library
3. **Call those functions** with the correct calling convention
4. **Convert between Go and C types**

## Without purego (Manual approach)

Here's what you'd have to write manually:

```go
package main

import (
    "syscall"
    "unsafe"
)

// Windows example - would be different on Linux/macOS
func main() {
    // 1. Load SDL3.dll
    sdl3dll, err := syscall.LoadLibrary("SDL3.dll")
    if err != nil {
        panic(err)
    }
    defer syscall.FreeLibrary(sdl3dll)
    
    // 2. Get function address
    initProc, err := syscall.GetProcAddress(sdl3dll, "SDL_Init")
    if err != nil {
        panic(err)
    }
    
    // 3. Call the function manually
    flags := uintptr(0x00000020) // SDL_INIT_VIDEO
    ret, _, _ := syscall.Syscall(initProc, 1, flags, 0, 0)
    
    if ret != 0 {
        panic("SDL_Init failed")
    }
    
    // Do the same for every SDL function you want to call...
    createWindowProc, _ := syscall.GetProcAddress(sdl3dll, "SDL_CreateWindow")
    titlePtr := uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("My Window")))
    x, y, w, h := uintptr(100), uintptr(100), uintptr(800), uintptr(600)
    windowFlags := uintptr(0x00000008) // SDL_WINDOW_SHOWN
    
    windowPtr, _, _ := syscall.Syscall6(createWindowProc, 5, titlePtr, w, h, windowFlags, 0, 0)
    // ... and so on for every function
}
```

**Problems:**
- Platform-specific code (Windows syscall vs Linux dlopen vs macOS dylib)
- Manual memory management
- No type safety
- Lots of boilerplate
- Different calling conventions per platform

## What purego does

Purego abstracts all this platform-specific complexity:

```go
import "github.com/ebitengine/purego"

// 1. Load library (purego handles Windows/Linux/macOS differences)
lib, err := purego.Dlopen("SDL3.dll", purego.RTLD_NOW)

// 2. Create a Go function variable
var sdl_Init func(flags uint32) int32

// 3. purego connects the Go function to the C function
purego.RegisterLibFunc(&sdl_Init, lib, "SDL_Init")

// 4. Now you can call it like a normal Go function!
result := sdl_Init(0x00000020)
```

## purego's Implementation

Under the hood, purego:

### 1. **Platform Detection**
```go
//go:build windows
func dlopen(path string, mode int) (uintptr, error) {
    return syscall.LoadLibrary(path)
}

//go:build linux
func dlopen(path string, mode int) (uintptr, error) {
    // Uses cgo-free dlopen implementation
}
```

### 2. **Function Registration**
```go
func RegisterLibFunc(fptr interface{}, handle uintptr, name string) {
    // Get function address from library
    addr := dlsym(handle, name)
    
    // Use Go's reflect package to create a callable function
    fn := reflect.ValueOf(fptr).Elem()
    
    // Create wrapper that handles calling convention
    wrapper := makeWrapper(addr, fn.Type())
    fn.Set(wrapper)
}
```

### 3. **Calling Convention Handling**
```go
func makeWrapper(addr uintptr, fnType reflect.Type) reflect.Value {
    return reflect.MakeFunc(fnType, func(args []reflect.Value) []reflect.Value {
        // Convert Go values to C values
        cArgs := convertGoArgsToC(args)
        
        // Call the C function with platform-specific assembly
        result := callCFunction(addr, cArgs)
        
        // Convert C return values back to Go
        return convertCResultToGo(result, fnType)
    })
}
```

### 4. **Assembly Bridges**
purego includes hand-written assembly for different architectures:

```assembly
// amd64 calling convention
TEXT ·callCFunction(SB), NOSPLIT, $0
    // Set up registers according to System V ABI (Linux) or Microsoft ABI (Windows)
    MOVQ addr+0(FP), AX
    // Load arguments into correct registers
    // Call function
    CALL AX
    // Return result
    RET
```

## What purego saves you from

Without purego, for cross-platform SDL3 bindings, you'd need:

1. **Windows-specific syscall code** (~200 lines)
2. **Linux-specific dlopen code** (~200 lines)  
3. **macOS-specific dylib code** (~200 lines)
4. **Assembly calling convention bridges** (~500+ lines per architecture)
5. **Type conversion utilities** (~300 lines)
6. **Error handling abstractions** (~100 lines)

**Total: ~1500+ lines of complex, platform-specific, assembly-heavy code**

## With purego

```go
import "github.com/ebitengine/purego"

var sdl_Init func(flags uint32) int32
purego.RegisterLibFunc(&sdl_Init, lib, "SDL_Init")
```

**Total: 2 lines of simple, cross-platform Go code**

## The Alternative: CGO

```go
/*
#cgo LDFLAGS: -lSDL3
#include <SDL3/SDL.h>
*/
import "C"

func Init(flags uint32) error {
    return C.SDL_Init(C.Uint32(flags))
}
```

CGO is simpler to write but:
- Requires C compiler at build time
- Harder to cross-compile
- Can't use with TinyGo/WASM
- Slower builds

## Conclusion

**purego** = **Dynamic library loading + Function calling + Type conversion + Platform abstraction**

It's essentially a **pure Go replacement for CGO** when you just need to call C functions from shared libraries.