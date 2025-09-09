// Window management functions for SDL3 Go bindings
package sdl

import (
	"unsafe"
)

// Window represents an SDL window
type Window struct {
	ptr uintptr
}

// Renderer represents an SDL renderer
type Renderer struct {
	ptr uintptr
}

// Display represents display information
type Display struct {
	ID   uint32
	Name string
}

// DisplayMode represents a display mode
type DisplayMode struct {
	DisplayID    uint32
	Format       uint32
	W            int32
	H            int32
	PixelDensity float32
	RefreshRate  float32
}

// Window position constants
const (
	WINDOWPOS_UNDEFINED = 0x1FFF0000
	WINDOWPOS_CENTERED  = 0x2FFF0000
)

// Window hit test results
const (
	HITTEST_NORMAL             = 0
	HITTEST_DRAGGABLE          = 1
	HITTEST_RESIZE_TOPLEFT     = 2
	HITTEST_RESIZE_TOP         = 3
	HITTEST_RESIZE_TOPRIGHT    = 4
	HITTEST_RESIZE_RIGHT       = 5
	HITTEST_RESIZE_BOTTOMRIGHT = 6
	HITTEST_RESIZE_BOTTOM      = 7
	HITTEST_RESIZE_BOTTOMLEFT  = 8
	HITTEST_RESIZE_LEFT        = 9
)

// Flash operation constants
const (
	FLASH_CANCEL        = 0
	FLASH_BRIEFLY       = 1
	FLASH_UNTIL_FOCUSED = 2
)

var (
	// Window function pointers
	sdl_CreateWindow      func(title *byte, w, h int32, flags uint32) uintptr
	sdl_DestroyWindow     func(window uintptr)
	sdl_SetWindowTitle    func(window uintptr, title *byte)
	sdl_GetWindowTitle    func(window uintptr) *byte
	sdl_ShowWindow        func(window uintptr) bool
	sdl_HideWindow        func(window uintptr) bool
	sdl_RaiseWindow       func(window uintptr) bool
	sdl_MaximizeWindow    func(window uintptr) bool
	sdl_MinimizeWindow    func(window uintptr) bool
	sdl_RestoreWindow     func(window uintptr) bool
	sdl_GetWindowSize     func(window uintptr, w, h *int32) bool
	sdl_SetWindowSize     func(window uintptr, w, h int32) bool
	sdl_GetWindowPosition func(window uintptr, x, y *int32) bool
	sdl_SetWindowPosition func(window uintptr, x, y int32) bool

	// Additional window function pointers
	sdl_GetDisplays                     func(count *int32) uintptr
	sdl_GetPrimaryDisplay               func() uint32
	sdl_GetDisplayProperties            func(displayID uint32) uintptr
	sdl_GetDisplayName                  func(displayID uint32) *byte
	sdl_GetDisplayBounds                func(displayID uint32, rect uintptr) int32
	sdl_GetDisplayUsableBounds          func(displayID uint32, rect uintptr) int32
	sdl_GetNaturalDisplayOrientation    func(displayID uint32) int32
	sdl_GetCurrentDisplayOrientation    func(displayID uint32) int32
	sdl_GetDisplayContentScale          func(displayID uint32, scale *float32) int32
	sdl_GetFullscreenDisplayModes       func(displayID uint32, count *int32) uintptr
	sdl_GetClosestFullscreenDisplayMode func(displayID uint32, w, h int32, refresh_rate float32, include_high_density_modes bool) uintptr
	sdl_GetDesktopDisplayMode           func(displayID uint32) uintptr
	sdl_GetCurrentDisplayMode           func(displayID uint32) uintptr
	sdl_GetWindowDisplayScale           func(window uintptr, scale *float32) int32
	sdl_SetWindowFullscreenMode         func(window uintptr, mode uintptr) int32
	sdl_GetWindowFullscreenMode         func(window uintptr) uintptr
	sdl_SetWindowFullscreen             func(window uintptr, fullscreen bool) int32
	sdl_GetWindowFromID                 func(id uint32) uintptr
	sdl_GetWindowID                     func(window uintptr) uint32
	sdl_GetWindowParent                 func(window uintptr) uintptr
	sdl_GetWindowProperties             func(window uintptr) uintptr
	sdl_GetWindowFlags                  func(window uintptr) uint32
	sdl_SetWindowIcon                   func(window uintptr, icon uintptr) int32
	sdl_GetWindowSafeArea               func(window uintptr, rect uintptr) int32
	sdl_SetWindowAspectRatio            func(window uintptr, min_aspect, max_aspect float32) int32
	sdl_GetWindowAspectRatio            func(window uintptr, min_aspect, max_aspect *float32) int32
	sdl_GetWindowBordersSize            func(window uintptr, top, left, bottom, right *int32) int32
	sdl_GetWindowSizeInPixels           func(window uintptr, w, h *int32) int32
	sdl_SetWindowMinimumSize            func(window uintptr, min_w, min_h int32) int32
	sdl_GetWindowMinimumSize            func(window uintptr, w, h *int32) int32
	sdl_SetWindowMaximumSize            func(window uintptr, max_w, max_h int32) int32
	sdl_GetWindowMaximumSize            func(window uintptr, w, h *int32) int32
	sdl_SetWindowBordered               func(window uintptr, bordered bool)
	sdl_SetWindowResizable              func(window uintptr, resizable bool)
	sdl_SetWindowAlwaysOnTop            func(window uintptr, on_top bool)
	sdl_SyncWindow                      func(window uintptr) int32
	sdl_UpdateWindowSurface             func(window uintptr) int32
	sdl_UpdateWindowSurfaceRects        func(window uintptr, rects uintptr, numrects int32) int32
	sdl_SetWindowGrab                   func(window uintptr, grabbed bool)
	sdl_SetWindowKeyboardGrab           func(window uintptr, grabbed bool)
	sdl_SetWindowMouseGrab              func(window uintptr, grabbed bool)
	sdl_GetWindowGrab                   func(window uintptr) bool
	sdl_GetWindowKeyboardGrab           func(window uintptr) bool
	sdl_GetWindowMouseGrab              func(window uintptr) bool
	sdl_GetGrabbedWindow                func() uintptr
	sdl_SetWindowMouseRect              func(window uintptr, rect uintptr) int32
	sdl_GetWindowMouseRect              func(window uintptr) uintptr
	sdl_SetWindowOpacity                func(window uintptr, opacity float32) int32
	sdl_GetWindowOpacity                func(window uintptr) float32
	sdl_SetWindowModalFor               func(modal_window, parent_window uintptr) int32
	sdl_SetWindowInputFocus             func(window uintptr) int32
	sdl_FlashWindow                     func(window uintptr, operation int32) int32
	sdl_ScreenSaverEnabled              func() bool
	sdl_EnableScreenSaver               func()
	sdl_DisableScreenSaver              func()
)

// Initialize window function pointers
func registerWindowFunctions() error {
	// Basic window functions with error checking
	if err := registerFunction(&sdl_CreateWindow, "SDL_CreateWindow"); err != nil {
		return err
	}
	// Register destroy for clean shutdown
	if err := registerFunction(&sdl_DestroyWindow, "SDL_DestroyWindow"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_ShowWindow, "SDL_ShowWindow"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_SetWindowTitle, "SDL_SetWindowTitle"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_GetWindowTitle, "SDL_GetWindowTitle"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_GetWindowSize, "SDL_GetWindowSize"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_SetWindowSize, "SDL_SetWindowSize"); err != nil {
		return err
	}

	// Skip extended window functions for now to avoid missing function errors
	// // purego.RegisterLibFunc(&sdl_GetDisplays, libSDL, "SDL_GetDisplays")
	// purego.RegisterLibFunc(&sdl_GetPrimaryDisplay, libSDL, "SDL_GetPrimaryDisplay")
	// purego.RegisterLibFunc(&sdl_GetDisplayProperties, libSDL, "SDL_GetDisplayProperties")
	// purego.RegisterLibFunc(&sdl_GetDisplayName, libSDL, "SDL_GetDisplayName")
	// purego.RegisterLibFunc(&sdl_GetDisplayBounds, libSDL, "SDL_GetDisplayBounds")
	// purego.RegisterLibFunc(&sdl_GetDisplayUsableBounds, libSDL, "SDL_GetDisplayUsableBounds")
	// purego.RegisterLibFunc(&sdl_GetNaturalDisplayOrientation, libSDL, "SDL_GetNaturalDisplayOrientation")
	// purego.RegisterLibFunc(&sdl_GetCurrentDisplayOrientation, libSDL, "SDL_GetCurrentDisplayOrientation")
	// purego.RegisterLibFunc(&sdl_GetDisplayContentScale, libSDL, "SDL_GetDisplayContentScale")
	// purego.RegisterLibFunc(&sdl_GetFullscreenDisplayModes, libSDL, "SDL_GetFullscreenDisplayModes")
	// purego.RegisterLibFunc(&sdl_GetClosestFullscreenDisplayMode, libSDL, "SDL_GetClosestFullscreenDisplayMode")
	// purego.RegisterLibFunc(&sdl_GetDesktopDisplayMode, libSDL, "SDL_GetDesktopDisplayMode")
	// purego.RegisterLibFunc(&sdl_GetCurrentDisplayMode, libSDL, "SDL_GetCurrentDisplayMode")
	// purego.RegisterLibFunc(&sdl_GetWindowDisplayScale, libSDL, "SDL_GetWindowDisplayScale")
	// purego.RegisterLibFunc(&sdl_SetWindowFullscreenMode, libSDL, "SDL_SetWindowFullscreenMode")
	// purego.RegisterLibFunc(&sdl_GetWindowFullscreenMode, libSDL, "SDL_GetWindowFullscreenMode")
	// purego.RegisterLibFunc(&sdl_SetWindowFullscreen, libSDL, "SDL_SetWindowFullscreen")
	// purego.RegisterLibFunc(&sdl_GetWindowFromID, libSDL, "SDL_GetWindowFromID")
	// purego.RegisterLibFunc(&sdl_GetWindowID, libSDL, "SDL_GetWindowID")
	// purego.RegisterLibFunc(&sdl_GetWindowParent, libSDL, "SDL_GetWindowParent")
	// purego.RegisterLibFunc(&sdl_GetWindowProperties, libSDL, "SDL_GetWindowProperties")
	// purego.RegisterLibFunc(&sdl_GetWindowFlags, libSDL, "SDL_GetWindowFlags")
	// purego.RegisterLibFunc(&sdl_SetWindowIcon, libSDL, "SDL_SetWindowIcon")
	// purego.RegisterLibFunc(&sdl_GetWindowSafeArea, libSDL, "SDL_GetWindowSafeArea")
	// purego.RegisterLibFunc(&sdl_SetWindowAspectRatio, libSDL, "SDL_SetWindowAspectRatio")
	// purego.RegisterLibFunc(&sdl_GetWindowAspectRatio, libSDL, "SDL_GetWindowAspectRatio")
	// purego.RegisterLibFunc(&sdl_GetWindowBordersSize, libSDL, "SDL_GetWindowBordersSize")
	// purego.RegisterLibFunc(&sdl_GetWindowSizeInPixels, libSDL, "SDL_GetWindowSizeInPixels")
	// purego.RegisterLibFunc(&sdl_SetWindowMinimumSize, libSDL, "SDL_SetWindowMinimumSize")
	// purego.RegisterLibFunc(&sdl_GetWindowMinimumSize, libSDL, "SDL_GetWindowMinimumSize")
	// purego.RegisterLibFunc(&sdl_SetWindowMaximumSize, libSDL, "SDL_SetWindowMaximumSize")
	// purego.RegisterLibFunc(&sdl_GetWindowMaximumSize, libSDL, "SDL_GetWindowMaximumSize")
	// purego.RegisterLibFunc(&sdl_SetWindowBordered, libSDL, "SDL_SetWindowBordered")
	// purego.RegisterLibFunc(&sdl_SetWindowResizable, libSDL, "SDL_SetWindowResizable")
	// purego.RegisterLibFunc(&sdl_SetWindowAlwaysOnTop, libSDL, "SDL_SetWindowAlwaysOnTop")
	// purego.RegisterLibFunc(&sdl_SyncWindow, libSDL, "SDL_SyncWindow")
	// purego.RegisterLibFunc(&sdl_UpdateWindowSurface, libSDL, "SDL_UpdateWindowSurface")
	// purego.RegisterLibFunc(&sdl_UpdateWindowSurfaceRects, libSDL, "SDL_UpdateWindowSurfaceRects")
	// purego.RegisterLibFunc(&sdl_SetWindowGrab, libSDL, "SDL_SetWindowGrab")
	// purego.RegisterLibFunc(&sdl_SetWindowKeyboardGrab, libSDL, "SDL_SetWindowKeyboardGrab")
	// purego.RegisterLibFunc(&sdl_SetWindowMouseGrab, libSDL, "SDL_SetWindowMouseGrab")
	// purego.RegisterLibFunc(&sdl_GetWindowGrab, libSDL, "SDL_GetWindowGrab")
	// purego.RegisterLibFunc(&sdl_GetWindowKeyboardGrab, libSDL, "SDL_GetWindowKeyboardGrab")
	// purego.RegisterLibFunc(&sdl_GetWindowMouseGrab, libSDL, "SDL_GetWindowMouseGrab")
	// purego.RegisterLibFunc(&sdl_GetGrabbedWindow, libSDL, "SDL_GetGrabbedWindow")
	// purego.RegisterLibFunc(&sdl_SetWindowMouseRect, libSDL, "SDL_SetWindowMouseRect")
	// purego.RegisterLibFunc(&sdl_GetWindowMouseRect, libSDL, "SDL_GetWindowMouseRect")
	// purego.RegisterLibFunc(&sdl_SetWindowOpacity, libSDL, "SDL_SetWindowOpacity")
	// purego.RegisterLibFunc(&sdl_GetWindowOpacity, libSDL, "SDL_GetWindowOpacity")
	// purego.RegisterLibFunc(&sdl_SetWindowModalFor, libSDL, "SDL_SetWindowModalFor")
	// purego.RegisterLibFunc(&sdl_SetWindowInputFocus, libSDL, "SDL_SetWindowInputFocus")
	// purego.RegisterLibFunc(&sdl_FlashWindow, libSDL, "SDL_FlashWindow")
	// purego.RegisterLibFunc(&sdl_ScreenSaverEnabled, libSDL, "SDL_ScreenSaverEnabled")
	// purego.RegisterLibFunc(&sdl_EnableScreenSaver, libSDL, "SDL_EnableScreenSaver")
	// Skip extended functions for now to avoid function not found errors
	// // purego.RegisterLibFunc(&sdl_DisableScreenSaver, libSDL, "SDL_DisableScreenSaver")
	return nil
}

// Display functions

// GetDisplays returns information about available displays.
func GetDisplays() ([]Display, error) {
	clearError()
	var count int32
	ptr := sdl_GetDisplays(&count)
	if ptr == 0 {
		return nil, getError()
	}

	displays := make([]Display, count)
	displayIDs := (*[1000]uint32)(unsafe.Pointer(ptr))[:count:count]

	for i, id := range displayIDs {
		displays[i] = Display{
			ID:   id,
			Name: GetDisplayName(id),
		}
	}

	return displays, nil
}

// GetPrimaryDisplay returns the instance ID of the primary display.
func GetPrimaryDisplay() uint32 {
	return sdl_GetPrimaryDisplay()
}

// GetDisplayName returns the name of a display.
func GetDisplayName(displayID uint32) string {
	ptr := sdl_GetDisplayName(displayID)
	if ptr == nil {
		return ""
	}
	return ptrToString(ptr)
}

// GetDisplayBounds returns the desktop area represented by a display.
func GetDisplayBounds(displayID uint32) (x, y, w, h int32, err error) {
	clearError()
	rect := make([]int32, 4) // x, y, w, h
	if result := sdl_GetDisplayBounds(displayID, uintptr(unsafe.Pointer(&rect[0]))); result != 0 {
		return 0, 0, 0, 0, getError()
	}
	return rect[0], rect[1], rect[2], rect[3], nil
}

// GetDisplayUsableBounds returns the usable desktop area represented by a display.
func GetDisplayUsableBounds(displayID uint32) (x, y, w, h int32, err error) {
	clearError()
	rect := make([]int32, 4) // x, y, w, h
	if result := sdl_GetDisplayUsableBounds(displayID, uintptr(unsafe.Pointer(&rect[0]))); result != 0 {
		return 0, 0, 0, 0, getError()
	}
	return rect[0], rect[1], rect[2], rect[3], nil
}

// GetDisplayContentScale returns the content scale of a display.
func GetDisplayContentScale(displayID uint32) (float32, error) {
	clearError()
	var scale float32
	if result := sdl_GetDisplayContentScale(displayID, &scale); result != 0 {
		return 0, getError()
	}
	return scale, nil
}

// Window creation functions

// CreateWindow creates a window with the specified dimensions and flags.
func CreateWindow(title string, w, h int32, flags uint32) (*Window, error) {
	return CreateWindowMinimal(title, w, h, flags)
}

// Window methods

// Destroy destroys the window.
func (w *Window) Destroy() {
	if w != nil && w.ptr != 0 {
		sdl_DestroyWindow(w.ptr)
		w.ptr = 0
	}
}

// GetID returns the window's unique ID.
func (w *Window) GetID() uint32 {
	return sdl_GetWindowID(w.ptr)
}

// GetFlags returns the window flags.
func (w *Window) GetFlags() uint32 {
	return sdl_GetWindowFlags(w.ptr)
}

// SetTitle sets the window's title.
func (w *Window) SetTitle(title string) {
	titlePtr := stringToPtr(title)
	sdl_SetWindowTitle(w.ptr, titlePtr)
}

// GetTitle returns the window's title.
func (w *Window) GetTitle() string {
	ptr := sdl_GetWindowTitle(w.ptr)
	if ptr == nil {
		return ""
	}
	return ptrToString(ptr)
}

// SetPosition sets the window's position.
func (w *Window) SetPosition(x, y int32) error {
	clearError()
	if result := sdl_SetWindowPosition(w.ptr, x, y); !result {
		return getError()
	}
	return nil
}

// GetPosition returns the window's position.
func (w *Window) GetPosition() (x, y int32, err error) {
	clearError()
	if result := sdl_GetWindowPosition(w.ptr, &x, &y); !result {
		return 0, 0, getError()
	}
	return x, y, nil
}

// SetSize sets the window's size.
func (w *Window) SetSize(width, height int32) error {
	clearError()
	if result := sdl_SetWindowSize(w.ptr, width, height); !result {
		return getError()
	}
	return nil
}

// GetSize returns the window's size.
func (w *Window) GetSize() (width, height int32, err error) {
	clearError()
	if result := sdl_GetWindowSize(w.ptr, &width, &height); !result {
		return 0, 0, getError()
	}
	return width, height, nil
}

// GetSizeInPixels returns the window's size in pixels.
func (w *Window) GetSizeInPixels() (width, height int32, err error) {
	clearError()
	if result := sdl_GetWindowSizeInPixels(w.ptr, &width, &height); result != 0 {
		return 0, 0, getError()
	}
	return width, height, nil
}

// SetMinimumSize sets the minimum size of the window.
func (w *Window) SetMinimumSize(minWidth, minHeight int32) error {
	clearError()
	if result := sdl_SetWindowMinimumSize(w.ptr, minWidth, minHeight); result != 0 {
		return getError()
	}
	return nil
}

// GetMinimumSize returns the minimum size of the window.
func (w *Window) GetMinimumSize() (minWidth, minHeight int32, err error) {
	clearError()
	if result := sdl_GetWindowMinimumSize(w.ptr, &minWidth, &minHeight); result != 0 {
		return 0, 0, getError()
	}
	return minWidth, minHeight, nil
}

// SetMaximumSize sets the maximum size of the window.
func (w *Window) SetMaximumSize(maxWidth, maxHeight int32) error {
	clearError()
	if result := sdl_SetWindowMaximumSize(w.ptr, maxWidth, maxHeight); result != 0 {
		return getError()
	}
	return nil
}

// GetMaximumSize returns the maximum size of the window.
func (w *Window) GetMaximumSize() (maxWidth, maxHeight int32, err error) {
	clearError()
	if result := sdl_GetWindowMaximumSize(w.ptr, &maxWidth, &maxHeight); result != 0 {
		return 0, 0, getError()
	}
	return maxWidth, maxHeight, nil
}

// SetBordered sets whether the window has a border.
func (w *Window) SetBordered(bordered bool) {
	sdl_SetWindowBordered(w.ptr, bordered)
}

// SetResizable sets whether the window is resizable.
func (w *Window) SetResizable(resizable bool) {
	sdl_SetWindowResizable(w.ptr, resizable)
}

// SetAlwaysOnTop sets whether the window should always be on top.
func (w *Window) SetAlwaysOnTop(onTop bool) {
	sdl_SetWindowAlwaysOnTop(w.ptr, onTop)
}

// Show shows the window.
func (w *Window) Show() error {
	clearError()
	if result := sdl_ShowWindow(w.ptr); !result {
		return getError()
	}
	return nil
}

// Hide hides the window.
func (w *Window) Hide() error {
	clearError()
	if result := sdl_HideWindow(w.ptr); !result {
		return getError()
	}
	return nil
}

// Raise raises the window above other windows and sets the input focus.
func (w *Window) Raise() error {
	clearError()
	if result := sdl_RaiseWindow(w.ptr); !result {
		return getError()
	}
	return nil
}

// Maximize maximizes the window.
func (w *Window) Maximize() error {
	clearError()
	if result := sdl_MaximizeWindow(w.ptr); !result {
		return getError()
	}
	return nil
}

// Minimize minimizes the window.
func (w *Window) Minimize() error {
	clearError()
	if result := sdl_MinimizeWindow(w.ptr); !result {
		return getError()
	}
	return nil
}

// Restore restores the size and position of a minimized or maximized window.
func (w *Window) Restore() error {
	clearError()
	if result := sdl_RestoreWindow(w.ptr); !result {
		return getError()
	}
	return nil
}

// SetFullscreen sets the window's fullscreen state.
func (w *Window) SetFullscreen(fullscreen bool) error {
	clearError()
	if result := sdl_SetWindowFullscreen(w.ptr, fullscreen); result != 0 {
		return getError()
	}
	return nil
}

// Sync waits for the window to be shown.
func (w *Window) Sync() error {
	clearError()
	if result := sdl_SyncWindow(w.ptr); result != 0 {
		return getError()
	}
	return nil
}

// SetGrab sets the window's grab mode.
func (w *Window) SetGrab(grabbed bool) {
	sdl_SetWindowGrab(w.ptr, grabbed)
}

// SetKeyboardGrab sets the window's keyboard grab mode.
func (w *Window) SetKeyboardGrab(grabbed bool) {
	sdl_SetWindowKeyboardGrab(w.ptr, grabbed)
}

// SetMouseGrab sets the window's mouse grab mode.
func (w *Window) SetMouseGrab(grabbed bool) {
	sdl_SetWindowMouseGrab(w.ptr, grabbed)
}

// GetGrab returns the window's grab mode.
func (w *Window) GetGrab() bool {
	return sdl_GetWindowGrab(w.ptr)
}

// GetKeyboardGrab returns the window's keyboard grab mode.
func (w *Window) GetKeyboardGrab() bool {
	return sdl_GetWindowKeyboardGrab(w.ptr)
}

// GetMouseGrab returns the window's mouse grab mode.
func (w *Window) GetMouseGrab() bool {
	return sdl_GetWindowMouseGrab(w.ptr)
}

// SetOpacity sets the window's opacity.
func (w *Window) SetOpacity(opacity float32) error {
	clearError()
	if result := sdl_SetWindowOpacity(w.ptr, opacity); result != 0 {
		return getError()
	}
	return nil
}

// GetOpacity returns the window's opacity.
func (w *Window) GetOpacity() float32 {
	return sdl_GetWindowOpacity(w.ptr)
}

// SetModalFor makes this window a modal dialog for another window.
func (w *Window) SetModalFor(parent *Window) error {
	clearError()
	var parentPtr uintptr
	if parent != nil {
		parentPtr = parent.ptr
	}
	if result := sdl_SetWindowModalFor(w.ptr, parentPtr); result != 0 {
		return getError()
	}
	return nil
}

// SetInputFocus explicitly sets input focus to this window.
func (w *Window) SetInputFocus() error {
	clearError()
	if result := sdl_SetWindowInputFocus(w.ptr); result != 0 {
		return getError()
	}
	return nil
}

// Flash requests user attention for this window.
func (w *Window) Flash(operation int32) error {
	clearError()
	if result := sdl_FlashWindow(w.ptr, operation); result != 0 {
		return getError()
	}
	return nil
}

// FlashBriefly flashes the window briefly to get attention.
func (w *Window) FlashBriefly() error {
	return w.Flash(FLASH_BRIEFLY)
}

// FlashUntilFocused flashes the window until it receives focus.
func (w *Window) FlashUntilFocused() error {
	return w.Flash(FLASH_UNTIL_FOCUSED)
}

// StopFlashing stops the window from flashing.
func (w *Window) StopFlashing() error {
	return w.Flash(FLASH_CANCEL)
}

// Utility functions

// GetWindowFromID returns the window associated with an ID.
func GetWindowFromID(id uint32) *Window {
	ptr := sdl_GetWindowFromID(id)
	if ptr == 0 {
		return nil
	}
	return &Window{ptr: ptr}
}

// GetGrabbedWindow returns the window that currently has grabbed input.
func GetGrabbedWindow() *Window {
	ptr := sdl_GetGrabbedWindow()
	if ptr == 0 {
		return nil
	}
	return &Window{ptr: ptr}
}

// Screen saver functions

// IsScreenSaverEnabled returns whether the screen saver is currently enabled.
func IsScreenSaverEnabled() bool {
	return sdl_ScreenSaverEnabled()
}

// EnableScreenSaver enables the screen saver.
func EnableScreenSaver() {
	sdl_EnableScreenSaver()
}

// CreateRenderer creates a renderer for the window using the best available rendering driver.
func (w *Window) CreateRenderer() (*Renderer, error) {
	return CreateRenderer(w, "")
}

// CreateRendererWithDriver creates a renderer for the window using the specified driver.
func (w *Window) CreateRendererWithDriver(driverName string) (*Renderer, error) {
	return CreateRenderer(w, driverName)
}

// DisableScreenSaver disables the screen saver.
func DisableScreenSaver() {
	sdl_DisableScreenSaver()
}
