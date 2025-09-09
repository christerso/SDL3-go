// Minimal SDL3 functions for game demo
package sdl

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Essential function pointers for the game
var (
	sdl_CreateWindowMinimal           func(title *byte, w, h int32, flags uint32) uintptr
	sdl_CreateWindowAndRendererMinimal func(title *byte, width, height int32, window_flags uint32, window, renderer *uintptr) bool
	sdl_CreateRendererMinimal         func(window uintptr, name *byte) uintptr
	sdl_PumpEventsMinimal             func()
	sdl_PollEventMinimal              func(event uintptr) bool
	sdl_SetRenderDrawColorMinimal func(renderer uintptr, r, g, b, a uint8) bool
	sdl_RenderClearMinimal        func(renderer uintptr) bool
	sdl_RenderFillRectMinimal     func(renderer uintptr, rect uintptr) bool
	sdl_RenderRectMinimal         func(renderer uintptr, rect uintptr) bool
	sdl_RenderPresentMinimal      func(renderer uintptr) bool
)

// Register minimal functions needed for the game
func RegisterMinimalFunctions() error {
	if err := registerFunction(&sdl_CreateWindowMinimal, "SDL_CreateWindow"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_CreateWindowAndRendererMinimal, "SDL_CreateWindowAndRenderer"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_CreateRendererMinimal, "SDL_CreateRenderer"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_PumpEventsMinimal, "SDL_PumpEvents"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_PollEventMinimal, "SDL_PollEvent"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_SetRenderDrawColorMinimal, "SDL_SetRenderDrawColor"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderClearMinimal, "SDL_RenderClear"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderFillRectMinimal, "SDL_RenderFillRect"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderRectMinimal, "SDL_RenderRect"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderPresentMinimal, "SDL_RenderPresent"); err != nil {
		return err
	}
	// Ensure proper cleanup is available in minimal mode
	if err := registerFunction(&sdl_DestroyWindow, "SDL_DestroyWindow"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_DestroyRenderer, "SDL_DestroyRenderer"); err != nil {
		return err
	}
	return nil
}

// Minimal versions of the functions for the demo
func CreateWindowMinimal(title string, w, h int32, flags uint32) (*Window, error) {
	clearError()
	titlePtr := stringToPtr(title)
	ptr := sdl_CreateWindowMinimal(titlePtr, w, h, flags)
	if ptr == 0 {
		return nil, getError()
	}

	window := &Window{ptr: ptr}
	return window, nil
}

// CreateWindowAndRendererMinimal creates both window and renderer in one call (more reliable)
func CreateWindowAndRendererMinimal(title string, width, height int32, windowFlags uint32) (*Window, *Renderer, error) {
	clearError()
	titlePtr := stringToPtr(title)
	var windowPtr, rendererPtr uintptr
	
	// Use SyscallN approach like the working implementation
	if runtime.GOOS == "windows" {
		// Get function address
		addr, err := syscall.GetProcAddress(syscall.Handle(libSDL), "SDL_CreateWindowAndRenderer")
		if err != nil {
			return nil, nil, fmt.Errorf("SDL_CreateWindowAndRenderer not found: %v", err)
		}
		
		// Call using direct syscall
		r1, _, _ := purego.SyscallN(addr, 
			uintptr(unsafe.Pointer(titlePtr)),
			uintptr(width),
			uintptr(height), 
			uintptr(windowFlags),
			uintptr(unsafe.Pointer(&windowPtr)),
			uintptr(unsafe.Pointer(&rendererPtr)))
		
		if uint8(r1) == 0 {
			return nil, nil, getError()
		}
	} else {
		if !sdl_CreateWindowAndRendererMinimal(titlePtr, width, height, windowFlags, &windowPtr, &rendererPtr) {
			return nil, nil, getError()
		}
	}
	
	return &Window{ptr: windowPtr}, &Renderer{ptr: rendererPtr}, nil
}

func CreateRendererMinimal(window *Window) (*Renderer, error) {
	clearError()
	ptr := sdl_CreateRendererMinimal(window.ptr, nil)
	if ptr == 0 {
		return nil, getError()
	}
	return &Renderer{ptr: ptr}, nil
}

func PollEventMinimal() *Event {
	// Pump events first to ensure window messages are processed
	sdl_PumpEventsMinimal()
	
	event := &Event{}
	if sdl_PollEventMinimal(uintptr(unsafe.Pointer(event))) {
		return event
	}
	return nil
}

func (r *Renderer) SetDrawColorMinimal(red, green, blue, alpha uint8) error {
	clearError()
	if result := sdl_SetRenderDrawColorMinimal(r.ptr, red, green, blue, alpha); !result {
		return getError()
	}
	return nil
}

func (r *Renderer) ClearMinimal() error {
	clearError()
	if result := sdl_RenderClearMinimal(r.ptr); !result {
		return getError()
	}
	return nil
}

func (r *Renderer) FillRectMinimal(rect *FRect) error {
	clearError()
	if result := sdl_RenderFillRectMinimal(r.ptr, uintptr(unsafe.Pointer(rect))); !result {
		return getError()
	}
	return nil
}

func (r *Renderer) DrawRectMinimal(rect *FRect) error {
	clearError()
	if result := sdl_RenderRectMinimal(r.ptr, uintptr(unsafe.Pointer(rect))); !result {
		return getError()
	}
	return nil
}

func (r *Renderer) PresentMinimal() error {
	clearError()
	if result := sdl_RenderPresentMinimal(r.ptr); !result {
		return getError()
	}
	return nil
}
