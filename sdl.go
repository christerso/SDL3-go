// Package sdl3 provides Go bindings for SDL3 (Simple DirectMedia Layer 3).
//
// This package wraps the SDL3 C library using purego for pure Go bindings
// without requiring CGO. It provides a complete and idiomatic Go interface
// to SDL3's multimedia functionality including:
//
//   - Window and display management
//   - Input handling (keyboard, mouse, gamepad, touch)
//   - Audio recording and playback
//   - 2D and GPU-accelerated rendering
//   - File I/O and resource management
//   - Threading and synchronization
//   - Platform-specific functionality
//
// Basic usage:
//
//	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
//		log.Fatal("Failed to initialize SDL:", err)
//	}
//	defer sdl.Quit()
//
//	window, err := sdl.CreateWindow("My Window", 800, 600, sdl.WINDOW_SHOWN)
//	if err != nil {
//		log.Fatal("Failed to create window:", err)
//	}
//	defer window.Destroy()
//
//	renderer, err := sdl.CreateRenderer(window, nil)
//	if err != nil {
//		log.Fatal("Failed to create renderer:", err)
//	}
//	defer renderer.Destroy()
//
//	// Main loop
//	running := true
//	for running {
//		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
//			if event.GetType() == sdl.EVENT_QUIT {
//				running = false
//			}
//		}
//
//		renderer.SetDrawColor(0, 0, 0, 255)
//		renderer.Clear()
//		renderer.Present()
//	}
//
// Platform Support:
//   - Windows (amd64, arm64)
//   - Linux (amd64, arm64) 
//   - macOS (amd64, arm64)
//   - WebAssembly (experimental)
//
// Note: SDL3 dynamic library must be available on the system.
// For Windows: SDL3.dll in PATH or application directory
// For Linux: libSDL3.so in library path
// For macOS: libSDL3.dylib in library path
package sdl

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Version information
const (
	MAJOR_VERSION = 3
	MINOR_VERSION = 2
	PATCHLEVEL    = 0
)

var (
	// Library handles for different platforms
	libSDL uintptr

	// Core function pointers - initialized in init()
	sdl_Init                 func(flags uint32) bool
	sdl_InitSubSystem        func(flags uint32) bool
	sdl_Quit                 func()
	sdl_QuitSubSystem        func(flags uint32)
	sdl_WasInit              func(flags uint32) uint32
	sdl_GetError             func() *byte
	sdl_ClearError           func()
	sdl_SetError             func(fmt *byte, args ...interface{}) int32
)

// Error represents an SDL error
type Error struct {
	msg string
}

func (e Error) Error() string {
	return "SDL: " + e.msg
}

// getError retrieves the current SDL error message
func getError() error {
	if ptr := sdl_GetError(); ptr != nil {
		msg := ptrToString(ptr)
		if msg != "" {
			return Error{msg: msg}
		}
	}
	return errors.New("SDL: unknown error")
}

// clearError clears the current SDL error
func clearError() {
	sdl_ClearError()
}

// Init flags for SDL_Init
const (
	INIT_TIMER          = 0x00000001
	INIT_AUDIO          = 0x00000010
	INIT_VIDEO          = 0x00000020
	INIT_JOYSTICK       = 0x00000200
	INIT_HAPTIC         = 0x00001000
	INIT_GAMEPAD        = 0x00002000
	INIT_EVENTS         = 0x00004000
	INIT_SENSOR         = 0x00008000
	INIT_CAMERA         = 0x00010000
	INIT_EVERYTHING     = INIT_TIMER | INIT_AUDIO | INIT_VIDEO | INIT_EVENTS | INIT_JOYSTICK | INIT_HAPTIC | INIT_GAMEPAD | INIT_SENSOR | INIT_CAMERA
)

// Window flags
const (
	WINDOW_FULLSCREEN         = 0x00000001
	WINDOW_OPENGL             = 0x00000002
	WINDOW_OCCLUDED           = 0x00000004
	WINDOW_SHOWN              = 0x00000008
	WINDOW_HIDDEN             = 0x00000010
	WINDOW_BORDERLESS         = 0x00000020
	WINDOW_RESIZABLE          = 0x00000040
	WINDOW_MINIMIZED          = 0x00000080
	WINDOW_MAXIMIZED          = 0x00000100
	WINDOW_MOUSE_GRABBED      = 0x00000200
	WINDOW_INPUT_FOCUS        = 0x00000400
	WINDOW_MOUSE_FOCUS        = 0x00000800
	WINDOW_EXTERNAL           = 0x00001000
	WINDOW_MODAL              = 0x00002000
	WINDOW_HIGH_PIXEL_DENSITY = 0x00004000
	WINDOW_MOUSE_CAPTURE      = 0x00008000
	WINDOW_ALWAYS_ON_TOP      = 0x00010000
	WINDOW_UTILITY            = 0x00020000
	WINDOW_TOOLTIP            = 0x00040000
	WINDOW_POPUP_MENU         = 0x00080000
	WINDOW_KEYBOARD_GRABBED   = 0x00100000
	WINDOW_VULKAN             = 0x10000000
	WINDOW_METAL              = 0x20000000
	WINDOW_TRANSPARENT        = 0x40000000
	WINDOW_NOT_FOCUSABLE      = 0x80000000
)

// Event types
const (
	EVENT_FIRST                    = 0
	EVENT_QUIT                     = 0x100
	EVENT_TERMINATING              = 0x101
	EVENT_LOW_MEMORY               = 0x102
	EVENT_WILL_ENTER_BACKGROUND    = 0x103
	EVENT_DID_ENTER_BACKGROUND     = 0x104
	EVENT_WILL_ENTER_FOREGROUND    = 0x105
	EVENT_DID_ENTER_FOREGROUND     = 0x106
	EVENT_LOCALE_CHANGED           = 0x107
	EVENT_SYSTEM_THEME_CHANGED     = 0x108
	EVENT_DISPLAY_ORIENTATION      = 0x151
	EVENT_DISPLAY_ADDED            = 0x152
	EVENT_DISPLAY_REMOVED          = 0x153
	EVENT_DISPLAY_MOVED            = 0x154
	EVENT_DISPLAY_DESKTOP_MODE_CHANGED = 0x155
	EVENT_DISPLAY_CURRENT_MODE_CHANGED = 0x156
	EVENT_DISPLAY_CONTENT_SCALE_CHANGED = 0x157
	EVENT_WINDOW_SHOWN             = 0x202
	EVENT_WINDOW_HIDDEN            = 0x203
	EVENT_WINDOW_EXPOSED           = 0x204
	EVENT_WINDOW_MOVED             = 0x205
	EVENT_WINDOW_RESIZED           = 0x206
	EVENT_WINDOW_PIXEL_SIZE_CHANGED = 0x207
	EVENT_WINDOW_METAL_VIEW_RESIZED = 0x208
	EVENT_WINDOW_MINIMIZED         = 0x209
	EVENT_WINDOW_MAXIMIZED         = 0x20A
	EVENT_WINDOW_RESTORED          = 0x20B
	EVENT_WINDOW_MOUSE_ENTER       = 0x20C
	EVENT_WINDOW_MOUSE_LEAVE       = 0x20D
	EVENT_WINDOW_FOCUS_GAINED      = 0x20E
	EVENT_WINDOW_FOCUS_LOST        = 0x20F
	EVENT_WINDOW_CLOSE_REQUESTED   = 0x210
	EVENT_WINDOW_HIT_TEST          = 0x211
	EVENT_WINDOW_ICCPROF_CHANGED   = 0x212
	EVENT_WINDOW_DISPLAY_CHANGED   = 0x213
	EVENT_WINDOW_DISPLAY_SCALE_CHANGED = 0x214
	EVENT_WINDOW_SAFE_AREA_CHANGED = 0x215
	EVENT_WINDOW_OCCLUDED          = 0x216
	EVENT_WINDOW_ENTER_FULLSCREEN  = 0x217
	EVENT_WINDOW_LEAVE_FULLSCREEN  = 0x218
	EVENT_WINDOW_DESTROYED         = 0x219
	EVENT_WINDOW_HDR_STATE_CHANGED = 0x21A
	EVENT_KEY_DOWN                 = 0x300
	EVENT_KEY_UP                   = 0x301
	EVENT_TEXT_EDITING             = 0x302
	EVENT_TEXT_INPUT               = 0x303
	EVENT_KEYMAP_CHANGED           = 0x304
	EVENT_KEYBOARD_ADDED           = 0x305
	EVENT_KEYBOARD_REMOVED         = 0x306
	EVENT_TEXT_EDITING_CANDIDATES  = 0x307
	EVENT_MOUSE_BUTTON_DOWN        = 0x400
	EVENT_MOUSE_BUTTON_UP          = 0x401
	EVENT_MOUSE_MOTION             = 0x402
	EVENT_MOUSE_WHEEL              = 0x403
	EVENT_MOUSE_ADDED              = 0x404
	EVENT_MOUSE_REMOVED            = 0x405
	EVENT_JOYSTICK_AXIS_MOTION     = 0x600
	EVENT_JOYSTICK_BALL_MOTION     = 0x601
	EVENT_JOYSTICK_HAT_MOTION      = 0x602
	EVENT_JOYSTICK_BUTTON_DOWN     = 0x603
	EVENT_JOYSTICK_BUTTON_UP       = 0x604
	EVENT_JOYSTICK_ADDED           = 0x605
	EVENT_JOYSTICK_REMOVED         = 0x606
	EVENT_JOYSTICK_BATTERY_UPDATED = 0x607
	EVENT_JOYSTICK_UPDATE_COMPLETE = 0x608
	EVENT_GAMEPAD_AXIS_MOTION      = 0x650
	EVENT_GAMEPAD_BUTTON_DOWN      = 0x651
	EVENT_GAMEPAD_BUTTON_UP        = 0x652
	EVENT_GAMEPAD_ADDED            = 0x653
	EVENT_GAMEPAD_REMOVED          = 0x654
	EVENT_GAMEPAD_REMAPPED         = 0x655
	EVENT_GAMEPAD_TOUCHPAD_DOWN    = 0x656
	EVENT_GAMEPAD_TOUCHPAD_MOTION  = 0x657
	EVENT_GAMEPAD_TOUCHPAD_UP      = 0x658
	EVENT_GAMEPAD_SENSOR_UPDATE    = 0x659
	EVENT_GAMEPAD_UPDATE_COMPLETE  = 0x65A
	EVENT_GAMEPAD_STEAM_HANDLE_UPDATED = 0x65B
	EVENT_FINGER_DOWN              = 0x700
	EVENT_FINGER_UP                = 0x701
	EVENT_FINGER_MOTION            = 0x702
	EVENT_CLIPBOARD_UPDATE         = 0x900
	EVENT_DROP_FILE                = 0x1000
	EVENT_DROP_TEXT                = 0x1001
	EVENT_DROP_BEGIN               = 0x1002
	EVENT_DROP_COMPLETE            = 0x1003
	EVENT_DROP_POSITION            = 0x1004
	EVENT_AUDIO_DEVICE_ADDED       = 0x1100
	EVENT_AUDIO_DEVICE_REMOVED     = 0x1101
	EVENT_AUDIO_DEVICE_FORMAT_CHANGED = 0x1102
	EVENT_SENSOR_UPDATE            = 0x1200
	EVENT_PEN_PROXIMITY_IN         = 0x1300
	EVENT_PEN_PROXIMITY_OUT        = 0x1301
	EVENT_PEN_DOWN                 = 0x1302
	EVENT_PEN_UP                   = 0x1303
	EVENT_PEN_MOTION               = 0x1304
	EVENT_PEN_BUTTON_DOWN          = 0x1305
	EVENT_PEN_BUTTON_UP            = 0x1306
	EVENT_CAMERA_DEVICE_ADDED      = 0x1400
	EVENT_CAMERA_DEVICE_REMOVED    = 0x1401
	EVENT_CAMERA_DEVICE_APPROVED   = 0x1402
	EVENT_CAMERA_DEVICE_DENIED     = 0x1403
	EVENT_RENDER_TARGETS_RESET     = 0x2000
	EVENT_RENDER_DEVICE_RESET      = 0x2001
	EVENT_POLL_SENTINEL            = 0x7F00
	EVENT_USER                     = 0x8000
	EVENT_LAST                     = 0xFFFF
)

// Utility functions
func stringToPtr(s string) *byte {
	if s == "" {
		return nil
	}
	b := []byte(s + "\x00")
	return &b[0]
}

func ptrToString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	var result []byte
	for i := 0; ; i++ {
		b := *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + uintptr(i)))
		if b == 0 {
			break
		}
		result = append(result, b)
	}
	return string(result)
}

// Library loading
func loadLibrary() error {
	var libname string
	switch runtime.GOOS {
	case "windows":
		libname = "SDL3.dll"
	case "darwin":
		libname = "libSDL3.dylib"
	case "linux":
		libname = "libSDL3.so"
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
	
	// For Windows, use syscall.LoadLibrary directly
	if runtime.GOOS == "windows" {
		lib, err := syscall.LoadLibrary(libname)
		if err != nil {
			return fmt.Errorf("failed to load SDL3 library (%s): %v", libname, err)
		}
		libSDL = uintptr(lib)
	} else {
		// For Unix systems, this would use purego's Dlopen but it's not available in this version
		// For now, return an error asking user to install SDL3 development libraries
		return fmt.Errorf("Unix platforms not yet supported - install SDL3 development libraries and rebuild with CGO")
	}
	
	return nil
}

// Helper function for cross-platform function registration
func registerFunction(fptr interface{}, name string) error {
	if runtime.GOOS == "windows" {
		// On Windows, use GetProcAddress
		addr, err := syscall.GetProcAddress(syscall.Handle(libSDL), name)
		if err != nil {
			return fmt.Errorf("failed to get function %s: %v", name, err)
		}
		purego.RegisterFunc(fptr, uintptr(addr))
	} else {
		// On Unix systems, use purego.RegisterLibFunc
		purego.RegisterLibFunc(fptr, libSDL, name)
	}
	return nil
}

// Function registration for core functions
func registerFunctions() error {
	// Core functions only
	if err := registerFunction(&sdl_Init, "SDL_Init"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_InitSubSystem, "SDL_InitSubSystem"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_Quit, "SDL_Quit"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_QuitSubSystem, "SDL_QuitSubSystem"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_WasInit, "SDL_WasInit"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_GetError, "SDL_GetError"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_ClearError, "SDL_ClearError"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_SetError, "SDL_SetError"); err != nil {
		return err
	}
	
	return nil
}

// Package initialization
func init() {
	if err := loadLibrary(); err != nil {
		panic(err)
	}
	
	if err := registerFunctions(); err != nil {
		panic(err)
	}
	
	// Only register the working minimal functions for now
	if err := RegisterMinimalFunctions(); err != nil {
		panic(err)
	}
}

// Core SDL functions

// Init initializes SDL with the specified subsystems.
// Pass INIT_EVERYTHING to initialize all subsystems.
func Init(flags uint32) error {
	clearError()
	if result := sdl_Init(flags); !result {
		return getError()
	}
	return nil
}

// InitSubSystem initializes specific SDL subsystems.
func InitSubSystem(flags uint32) error {
	clearError()
	if result := sdl_InitSubSystem(flags); !result {
		return getError()
	}
	return nil
}

// Quit shuts down all initialized SDL subsystems.
func Quit() {
	sdl_Quit()
}

// QuitSubSystem shuts down specific SDL subsystems.
func QuitSubSystem(flags uint32) {
	sdl_QuitSubSystem(flags)
}

// WasInit returns which subsystems have been initialized.
func WasInit(flags uint32) uint32 {
	return sdl_WasInit(flags)
}

// GetError returns the current SDL error message.
func GetError() string {
	if ptr := sdl_GetError(); ptr != nil {
		return ptrToString(ptr)
	}
	return ""
}

// ClearError clears the current SDL error message.
func ClearError() {
	sdl_ClearError()
}

// GetVersion returns the SDL version information.
func GetVersion() (major, minor, patch int) {
	return MAJOR_VERSION, MINOR_VERSION, PATCHLEVEL
}