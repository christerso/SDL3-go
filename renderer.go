// Rendering functions for SDL3 Go bindings
package sdl

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Texture represents an SDL texture
type Texture struct {
	ptr uintptr
}

// Surface represents an SDL surface
type Surface struct {
	ptr uintptr
}

// Rect represents a rectangle
type Rect struct {
	X int32
	Y int32
	W int32
	H int32
}

// FRect represents a floating-point rectangle
type FRect struct {
	X float32
	Y float32
	W float32
	H float32
}

// Point represents a point
type Point struct {
	X int32
	Y int32
}

// FPoint represents a floating-point point
type FPoint struct {
	X float32
	Y float32
}

// Color represents an RGBA color
type Color struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

// Blend modes
const (
	BLENDMODE_NONE    = 0x00000000
	BLENDMODE_BLEND   = 0x00000001
	BLENDMODE_ADD     = 0x00000002
	BLENDMODE_MOD     = 0x00000004
	BLENDMODE_MUL     = 0x00000008
	BLENDMODE_INVALID = 0x7FFFFFFF
)

// Scale modes
const (
	SCALEMODE_NEAREST = 0
	SCALEMODE_LINEAR  = 1
	SCALEMODE_BEST    = 2
)

// Flip constants
const (
	FLIP_NONE       = 0x00000000
	FLIP_HORIZONTAL = 0x00000001
	FLIP_VERTICAL   = 0x00000002
)

var (
	// Core renderer function pointers - SDL3 API
	sdl_CreateRenderer       func(window uintptr, name *byte) uintptr
	sdl_DestroyRenderer      func(renderer uintptr)
	sdl_SetRenderDrawColor   func(renderer uintptr, r, g, b, a uint8) bool
	sdl_RenderClear          func(renderer uintptr) bool
	sdl_RenderPresent        func(renderer uintptr) bool
	sdl_RenderFillRect       func(renderer uintptr, rect uintptr) bool
	sdl_RenderRect           func(renderer uintptr, rect uintptr) bool
	
	// Renderer function pointers
	sdl_GetNumRenderDrivers      func() int32
	sdl_GetRenderDriver          func(index int32) *byte
	sdl_CreateWindowAndRenderer  func(width, height int32, window_flags uint32, window, renderer *uintptr) int32
	sdl_CreateRendererWithProperties func(props uintptr) uintptr
	sdl_CreateSoftwareRenderer   func(surface uintptr) uintptr
	sdl_GetRenderer              func(window uintptr) uintptr
	sdl_GetRenderWindow          func(renderer uintptr) uintptr
	sdl_GetRendererName          func(renderer uintptr) *byte
	sdl_GetRendererProperties    func(renderer uintptr) uintptr
	sdl_GetRenderOutputSize      func(renderer uintptr, w, h *int32) int32
	sdl_GetCurrentRenderOutputSize func(renderer uintptr, w, h *int32) int32
	sdl_CreateTexture            func(renderer uintptr, format uint32, access int32, w, h int32) uintptr
	sdl_CreateTextureFromSurface func(renderer uintptr, surface uintptr) uintptr
	sdl_CreateTextureWithProperties func(renderer uintptr, props uintptr) uintptr
	sdl_GetTextureProperties     func(texture uintptr) uintptr
	sdl_GetTextureSize           func(texture uintptr, w, h *float32) int32
	sdl_SetTextureColorMod       func(texture uintptr, r, g, b uint8) int32
	sdl_SetTextureColorModFloat  func(texture uintptr, r, g, b float32) int32
	sdl_GetTextureColorMod       func(texture uintptr, r, g, b *uint8) int32
	sdl_GetTextureColorModFloat  func(texture uintptr, r, g, b *float32) int32
	sdl_SetTextureAlphaMod       func(texture uintptr, alpha uint8) int32
	sdl_SetTextureAlphaModFloat  func(texture uintptr, alpha float32) int32
	sdl_GetTextureAlphaMod       func(texture uintptr, alpha *uint8) int32
	sdl_GetTextureAlphaModFloat  func(texture uintptr, alpha *float32) int32
	sdl_SetTextureBlendMode      func(texture uintptr, blendMode int32) int32
	sdl_GetTextureBlendMode      func(texture uintptr, blendMode *int32) int32
	sdl_SetTextureScaleMode      func(texture uintptr, scaleMode int32) int32
	sdl_GetTextureScaleMode      func(texture uintptr, scaleMode *int32) int32
	sdl_UpdateTexture            func(texture uintptr, rect uintptr, pixels unsafe.Pointer, pitch int32) int32
	sdl_UpdateYUVTexture         func(texture uintptr, rect uintptr, Yplane unsafe.Pointer, Ypitch int32, Uplane unsafe.Pointer, Upitch int32, Vplane unsafe.Pointer, Vpitch int32) int32
	sdl_UpdateNVTexture          func(texture uintptr, rect uintptr, Yplane unsafe.Pointer, Ypitch int32, UVplane unsafe.Pointer, UVpitch int32) int32
	sdl_LockTexture              func(texture uintptr, rect uintptr, pixels *unsafe.Pointer, pitch *int32) int32
	sdl_LockTextureToSurface     func(texture uintptr, rect uintptr, surface *uintptr) int32
	sdl_UnlockTexture            func(texture uintptr)
	sdl_SetRenderTarget          func(renderer uintptr, texture uintptr) int32
	sdl_GetRenderTarget          func(renderer uintptr) uintptr
	sdl_SetRenderLogicalPresentation func(renderer uintptr, w, h int32, mode int32, scale_mode int32) int32
	sdl_GetRenderLogicalPresentation func(renderer uintptr, w, h *int32, mode, scale_mode *int32) int32
	sdl_GetRenderLogicalPresentationRect func(renderer uintptr, rect uintptr) int32
	sdl_RenderCoordinatesFromWindow func(renderer uintptr, window_x, window_y float32, x, y *float32) int32
	sdl_RenderCoordinatesToWindow func(renderer uintptr, x, y float32, window_x, window_y *float32) int32
	sdl_ConvertEventToRenderCoordinates func(renderer uintptr, event uintptr) int32
	sdl_SetRenderViewport        func(renderer uintptr, rect uintptr) int32
	sdl_GetRenderViewport        func(renderer uintptr, rect uintptr) int32
	sdl_RenderViewportSet        func(renderer uintptr) bool
	sdl_GetRenderSafeArea        func(renderer uintptr, rect uintptr) int32
	sdl_SetRenderClipRect        func(renderer uintptr, rect uintptr) int32
	sdl_GetRenderClipRect        func(renderer uintptr, rect uintptr) int32
	sdl_RenderClipEnabled        func(renderer uintptr) bool
	sdl_SetRenderScale           func(renderer uintptr, scaleX, scaleY float32) int32
	sdl_GetRenderScale           func(renderer uintptr, scaleX, scaleY *float32) int32
	sdl_SetRenderDrawColorFloat  func(renderer uintptr, r, g, b, a float32) int32
	sdl_GetRenderDrawColor       func(renderer uintptr, r, g, b, a *uint8) int32
	sdl_GetRenderDrawColorFloat  func(renderer uintptr, r, g, b, a *float32) int32
	sdl_SetRenderColorScale      func(renderer uintptr, scale float32) int32
	sdl_GetRenderColorScale      func(renderer uintptr, scale *float32) int32
	sdl_SetRenderDrawBlendMode   func(renderer uintptr, blendMode int32) int32
	sdl_GetRenderDrawBlendMode   func(renderer uintptr, blendMode *int32) int32
	sdl_RenderPoint              func(renderer uintptr, x, y float32) int32
	sdl_RenderPoints             func(renderer uintptr, points uintptr, count int32) int32
	sdl_RenderLine               func(renderer uintptr, x1, y1, x2, y2 float32) int32
	sdl_RenderLines              func(renderer uintptr, points uintptr, count int32) int32
	sdl_RenderRects              func(renderer uintptr, rects uintptr, count int32) int32
	sdl_RenderFillRects          func(renderer uintptr, rects uintptr, count int32) int32
	sdl_RenderTexture            func(renderer uintptr, texture uintptr, srcrect, dstrect uintptr) int32
	sdl_RenderTextureRotated     func(renderer uintptr, texture uintptr, srcrect, dstrect uintptr, angle float64, center uintptr, flip int32) int32
	sdl_RenderTexture9Grid       func(renderer uintptr, texture uintptr, srcrect, left_width, right_width, top_height, bottom_height float32, scale float32, dstrect uintptr) int32
	sdl_RenderGeometry           func(renderer uintptr, texture uintptr, vertices uintptr, num_vertices int32, indices uintptr, num_indices int32) int32
	sdl_RenderGeometryRaw        func(renderer uintptr, texture uintptr, xy uintptr, xy_stride int32, color uintptr, color_stride int32, uv uintptr, uv_stride int32, num_vertices int32, indices unsafe.Pointer, num_indices int32, size_indices int32) int32
	sdl_RenderReadPixels         func(renderer uintptr, rect uintptr, format uint32, pixels unsafe.Pointer, pitch int32) int32
	sdl_DestroyTexture           func(texture uintptr)
	sdl_FlushRenderer            func(renderer uintptr) int32
	sdl_GetRenderMetalLayer      func(renderer uintptr) unsafe.Pointer
	sdl_GetRenderMetalCommandEncoder func(renderer uintptr) unsafe.Pointer
	sdl_AddVulkanRenderSemaphores func(renderer uintptr, wait_stage_mask uint32, wait_semaphore int64, signal_semaphore int64) int32
	sdl_SetRenderVSync           func(renderer uintptr, vsync int32) int32
	sdl_GetRenderVSync           func(renderer uintptr, vsync *int32) int32
)

// Register renderer function pointers
func registerRendererFunctions() error {
	// Core renderer functions
	if err := registerFunction(&sdl_CreateRenderer, "SDL_CreateRenderer"); err != nil {
		return err
	}
	// Register destroy for clean shutdown
	if err := registerFunction(&sdl_DestroyRenderer, "SDL_DestroyRenderer"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_SetRenderDrawColor, "SDL_SetRenderDrawColor"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderClear, "SDL_RenderClear"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderPresent, "SDL_RenderPresent"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderFillRect, "SDL_RenderFillRect"); err != nil {
		return err
	}
	if err := registerFunction(&sdl_RenderRect, "SDL_RenderRect"); err != nil {
		return err
	}
	
	// Extended renderer functions
	purego.RegisterLibFunc(&sdl_GetNumRenderDrivers, libSDL, "SDL_GetNumRenderDrivers")
	purego.RegisterLibFunc(&sdl_GetRenderDriver, libSDL, "SDL_GetRenderDriver")
	purego.RegisterLibFunc(&sdl_CreateWindowAndRenderer, libSDL, "SDL_CreateWindowAndRenderer")
	purego.RegisterLibFunc(&sdl_CreateRendererWithProperties, libSDL, "SDL_CreateRendererWithProperties")
	purego.RegisterLibFunc(&sdl_CreateSoftwareRenderer, libSDL, "SDL_CreateSoftwareRenderer")
	purego.RegisterLibFunc(&sdl_GetRenderer, libSDL, "SDL_GetRenderer")
	purego.RegisterLibFunc(&sdl_GetRenderWindow, libSDL, "SDL_GetRenderWindow")
	purego.RegisterLibFunc(&sdl_GetRendererName, libSDL, "SDL_GetRendererName")
	purego.RegisterLibFunc(&sdl_GetRendererProperties, libSDL, "SDL_GetRendererProperties")
	purego.RegisterLibFunc(&sdl_GetRenderOutputSize, libSDL, "SDL_GetRenderOutputSize")
	purego.RegisterLibFunc(&sdl_GetCurrentRenderOutputSize, libSDL, "SDL_GetCurrentRenderOutputSize")
	purego.RegisterLibFunc(&sdl_CreateTexture, libSDL, "SDL_CreateTexture")
	purego.RegisterLibFunc(&sdl_CreateTextureFromSurface, libSDL, "SDL_CreateTextureFromSurface")
	purego.RegisterLibFunc(&sdl_CreateTextureWithProperties, libSDL, "SDL_CreateTextureWithProperties")
	purego.RegisterLibFunc(&sdl_GetTextureProperties, libSDL, "SDL_GetTextureProperties")
	purego.RegisterLibFunc(&sdl_GetTextureSize, libSDL, "SDL_GetTextureSize")
	purego.RegisterLibFunc(&sdl_SetTextureColorMod, libSDL, "SDL_SetTextureColorMod")
	purego.RegisterLibFunc(&sdl_SetTextureColorModFloat, libSDL, "SDL_SetTextureColorModFloat")
	purego.RegisterLibFunc(&sdl_GetTextureColorMod, libSDL, "SDL_GetTextureColorMod")
	purego.RegisterLibFunc(&sdl_GetTextureColorModFloat, libSDL, "SDL_GetTextureColorModFloat")
	purego.RegisterLibFunc(&sdl_SetTextureAlphaMod, libSDL, "SDL_SetTextureAlphaMod")
	purego.RegisterLibFunc(&sdl_SetTextureAlphaModFloat, libSDL, "SDL_SetTextureAlphaModFloat")
	purego.RegisterLibFunc(&sdl_GetTextureAlphaMod, libSDL, "SDL_GetTextureAlphaMod")
	purego.RegisterLibFunc(&sdl_GetTextureAlphaModFloat, libSDL, "SDL_GetTextureAlphaModFloat")
	purego.RegisterLibFunc(&sdl_SetTextureBlendMode, libSDL, "SDL_SetTextureBlendMode")
	purego.RegisterLibFunc(&sdl_GetTextureBlendMode, libSDL, "SDL_GetTextureBlendMode")
	purego.RegisterLibFunc(&sdl_SetTextureScaleMode, libSDL, "SDL_SetTextureScaleMode")
	purego.RegisterLibFunc(&sdl_GetTextureScaleMode, libSDL, "SDL_GetTextureScaleMode")
	purego.RegisterLibFunc(&sdl_UpdateTexture, libSDL, "SDL_UpdateTexture")
	purego.RegisterLibFunc(&sdl_UpdateYUVTexture, libSDL, "SDL_UpdateYUVTexture")
	purego.RegisterLibFunc(&sdl_UpdateNVTexture, libSDL, "SDL_UpdateNVTexture")
	purego.RegisterLibFunc(&sdl_LockTexture, libSDL, "SDL_LockTexture")
	purego.RegisterLibFunc(&sdl_LockTextureToSurface, libSDL, "SDL_LockTextureToSurface")
	purego.RegisterLibFunc(&sdl_UnlockTexture, libSDL, "SDL_UnlockTexture")
	purego.RegisterLibFunc(&sdl_SetRenderTarget, libSDL, "SDL_SetRenderTarget")
	purego.RegisterLibFunc(&sdl_GetRenderTarget, libSDL, "SDL_GetRenderTarget")
	purego.RegisterLibFunc(&sdl_SetRenderLogicalPresentation, libSDL, "SDL_SetRenderLogicalPresentation")
	purego.RegisterLibFunc(&sdl_GetRenderLogicalPresentation, libSDL, "SDL_GetRenderLogicalPresentation")
	purego.RegisterLibFunc(&sdl_GetRenderLogicalPresentationRect, libSDL, "SDL_GetRenderLogicalPresentationRect")
	purego.RegisterLibFunc(&sdl_RenderCoordinatesFromWindow, libSDL, "SDL_RenderCoordinatesFromWindow")
	purego.RegisterLibFunc(&sdl_RenderCoordinatesToWindow, libSDL, "SDL_RenderCoordinatesToWindow")
	purego.RegisterLibFunc(&sdl_ConvertEventToRenderCoordinates, libSDL, "SDL_ConvertEventToRenderCoordinates")
	purego.RegisterLibFunc(&sdl_SetRenderViewport, libSDL, "SDL_SetRenderViewport")
	purego.RegisterLibFunc(&sdl_GetRenderViewport, libSDL, "SDL_GetRenderViewport")
	purego.RegisterLibFunc(&sdl_RenderViewportSet, libSDL, "SDL_RenderViewportSet")
	purego.RegisterLibFunc(&sdl_GetRenderSafeArea, libSDL, "SDL_GetRenderSafeArea")
	purego.RegisterLibFunc(&sdl_SetRenderClipRect, libSDL, "SDL_SetRenderClipRect")
	purego.RegisterLibFunc(&sdl_GetRenderClipRect, libSDL, "SDL_GetRenderClipRect")
	purego.RegisterLibFunc(&sdl_RenderClipEnabled, libSDL, "SDL_RenderClipEnabled")
	purego.RegisterLibFunc(&sdl_SetRenderScale, libSDL, "SDL_SetRenderScale")
	purego.RegisterLibFunc(&sdl_GetRenderScale, libSDL, "SDL_GetRenderScale")
	purego.RegisterLibFunc(&sdl_SetRenderDrawColorFloat, libSDL, "SDL_SetRenderDrawColorFloat")
	purego.RegisterLibFunc(&sdl_GetRenderDrawColor, libSDL, "SDL_GetRenderDrawColor")
	purego.RegisterLibFunc(&sdl_GetRenderDrawColorFloat, libSDL, "SDL_GetRenderDrawColorFloat")
	purego.RegisterLibFunc(&sdl_SetRenderColorScale, libSDL, "SDL_SetRenderColorScale")
	purego.RegisterLibFunc(&sdl_GetRenderColorScale, libSDL, "SDL_GetRenderColorScale")
	purego.RegisterLibFunc(&sdl_SetRenderDrawBlendMode, libSDL, "SDL_SetRenderDrawBlendMode")
	purego.RegisterLibFunc(&sdl_GetRenderDrawBlendMode, libSDL, "SDL_GetRenderDrawBlendMode")
	purego.RegisterLibFunc(&sdl_RenderPoint, libSDL, "SDL_RenderPoint")
	purego.RegisterLibFunc(&sdl_RenderPoints, libSDL, "SDL_RenderPoints")
	purego.RegisterLibFunc(&sdl_RenderLine, libSDL, "SDL_RenderLine")
	purego.RegisterLibFunc(&sdl_RenderLines, libSDL, "SDL_RenderLines")
	purego.RegisterLibFunc(&sdl_RenderRects, libSDL, "SDL_RenderRects")
	purego.RegisterLibFunc(&sdl_RenderFillRects, libSDL, "SDL_RenderFillRects")
	purego.RegisterLibFunc(&sdl_RenderTexture, libSDL, "SDL_RenderTexture")
	purego.RegisterLibFunc(&sdl_RenderTextureRotated, libSDL, "SDL_RenderTextureRotated")
	purego.RegisterLibFunc(&sdl_RenderTexture9Grid, libSDL, "SDL_RenderTexture9Grid")
	purego.RegisterLibFunc(&sdl_RenderGeometry, libSDL, "SDL_RenderGeometry")
	purego.RegisterLibFunc(&sdl_RenderGeometryRaw, libSDL, "SDL_RenderGeometryRaw")
	purego.RegisterLibFunc(&sdl_RenderReadPixels, libSDL, "SDL_RenderReadPixels")
	purego.RegisterLibFunc(&sdl_DestroyTexture, libSDL, "SDL_DestroyTexture")
	purego.RegisterLibFunc(&sdl_FlushRenderer, libSDL, "SDL_FlushRenderer")
	purego.RegisterLibFunc(&sdl_GetRenderMetalLayer, libSDL, "SDL_GetRenderMetalLayer")
	purego.RegisterLibFunc(&sdl_GetRenderMetalCommandEncoder, libSDL, "SDL_GetRenderMetalCommandEncoder")
	purego.RegisterLibFunc(&sdl_AddVulkanRenderSemaphores, libSDL, "SDL_AddVulkanRenderSemaphores")
	purego.RegisterLibFunc(&sdl_SetRenderVSync, libSDL, "SDL_SetRenderVSync")
	purego.RegisterLibFunc(&sdl_GetRenderVSync, libSDL, "SDL_GetRenderVSync")
	return nil
}

// Renderer creation functions

// CreateRenderer creates a 2D rendering context for a window.
func CreateRenderer(window *Window, name string) (*Renderer, error) {
	return CreateRendererMinimal(window)
}

// CreateWindowAndRenderer creates a window and default renderer.
func CreateWindowAndRenderer(width, height int32, windowFlags uint32) (*Window, *Renderer, error) {
	clearError()
	var windowPtr, rendererPtr uintptr
	if result := sdl_CreateWindowAndRenderer(width, height, windowFlags, &windowPtr, &rendererPtr); result != 0 {
		return nil, nil, getError()
	}
	return &Window{ptr: windowPtr}, &Renderer{ptr: rendererPtr}, nil
}

// Renderer methods

// Destroy destroys the renderer.
func (r *Renderer) Destroy() {
	if r != nil && r.ptr != 0 {
		sdl_DestroyRenderer(r.ptr)
		r.ptr = 0
	}
}

// GetName returns the name of the renderer.
func (r *Renderer) GetName() string {
	ptr := sdl_GetRendererName(r.ptr)
	if ptr == nil {
		return ""
	}
	return ptrToString(ptr)
}

// GetOutputSize returns the output size in pixels of a rendering context.
func (r *Renderer) GetOutputSize() (width, height int32, err error) {
	clearError()
	if result := sdl_GetRenderOutputSize(r.ptr, &width, &height); result != 0 {
		return 0, 0, getError()
	}
	return width, height, nil
}

// SetDrawColor sets the color used for drawing operations.
func (r *Renderer) SetDrawColor(red, green, blue, alpha uint8) error {
	return r.SetDrawColorMinimal(red, green, blue, alpha)
}

// SetDrawColorFloat sets the color used for drawing operations (floating point).
func (r *Renderer) SetDrawColorFloat(red, green, blue, alpha float32) error {
	clearError()
	if result := sdl_SetRenderDrawColorFloat(r.ptr, red, green, blue, alpha); result != 0 {
		return getError()
	}
	return nil
}

// GetDrawColor gets the color used for drawing operations.
func (r *Renderer) GetDrawColor() (red, green, blue, alpha uint8, err error) {
	clearError()
	if result := sdl_GetRenderDrawColor(r.ptr, &red, &green, &blue, &alpha); result != 0 {
		return 0, 0, 0, 0, getError()
	}
	return red, green, blue, alpha, nil
}

// SetBlendMode sets the blend mode used for drawing operations.
func (r *Renderer) SetBlendMode(blendMode int32) error {
	clearError()
	if result := sdl_SetRenderDrawBlendMode(r.ptr, blendMode); result != 0 {
		return getError()
	}
	return nil
}

// GetBlendMode gets the blend mode used for drawing operations.
func (r *Renderer) GetBlendMode() (int32, error) {
	clearError()
	var blendMode int32
	if result := sdl_GetRenderDrawBlendMode(r.ptr, &blendMode); result != 0 {
		return 0, getError()
	}
	return blendMode, nil
}

// Clear clears the current rendering target with the drawing color.
func (r *Renderer) Clear() error {
	return r.ClearMinimal()
}

// DrawPoint draws a point on the current rendering target.
func (r *Renderer) DrawPoint(x, y float32) error {
	clearError()
	if result := sdl_RenderPoint(r.ptr, x, y); result != 0 {
		return getError()
	}
	return nil
}

// DrawLine draws a line on the current rendering target.
func (r *Renderer) DrawLine(x1, y1, x2, y2 float32) error {
	clearError()
	if result := sdl_RenderLine(r.ptr, x1, y1, x2, y2); result != 0 {
		return getError()
	}
	return nil
}

// DrawRect draws a rectangle on the current rendering target.
func (r *Renderer) DrawRect(rect *FRect) error {
	return r.DrawRectMinimal(rect)
}

// FillRect fills a rectangle on the current rendering target with the drawing color.
func (r *Renderer) FillRect(rect *FRect) error {
	return r.FillRectMinimal(rect)
}

// Present updates the screen with any rendering performed since the previous call.
func (r *Renderer) Present() error {
	return r.PresentMinimal()
}

// SetVSync sets whether to wait for the next refresh cycle when presenting.
func (r *Renderer) SetVSync(vsync int32) error {
	clearError()
	if result := sdl_SetRenderVSync(r.ptr, vsync); result != 0 {
		return getError()
	}
	return nil
}

// GetVSync gets the current V-sync setting.
func (r *Renderer) GetVSync() (int32, error) {
	clearError()
	var vsync int32
	if result := sdl_GetRenderVSync(r.ptr, &vsync); result != 0 {
		return 0, getError()
	}
	return vsync, nil
}

// CreateTexture creates a texture for a rendering context.
func (r *Renderer) CreateTexture(format uint32, access int32, w, h int32) (*Texture, error) {
	clearError()
	ptr := sdl_CreateTexture(r.ptr, format, access, w, h)
	if ptr == 0 {
		return nil, getError()
	}
	return &Texture{ptr: ptr}, nil
}

// Texture methods

// Destroy destroys the texture.
func (t *Texture) Destroy() {
	if t.ptr != 0 {
		sdl_DestroyTexture(t.ptr)
		t.ptr = 0
	}
}

// GetSize returns the size of the texture.
func (t *Texture) GetSize() (width, height float32, err error) {
	clearError()
	if result := sdl_GetTextureSize(t.ptr, &width, &height); result != 0 {
		return 0, 0, getError()
	}
	return width, height, nil
}

// SetColorMod sets an additional color value multiplied into render copy operations.
func (t *Texture) SetColorMod(red, green, blue uint8) error {
	clearError()
	if result := sdl_SetTextureColorMod(t.ptr, red, green, blue); result != 0 {
		return getError()
	}
	return nil
}

// GetColorMod gets the additional color value multiplied into render copy operations.
func (t *Texture) GetColorMod() (red, green, blue uint8, err error) {
	clearError()
	if result := sdl_GetTextureColorMod(t.ptr, &red, &green, &blue); result != 0 {
		return 0, 0, 0, getError()
	}
	return red, green, blue, nil
}

// SetAlphaMod sets an additional alpha value multiplied into render copy operations.
func (t *Texture) SetAlphaMod(alpha uint8) error {
	clearError()
	if result := sdl_SetTextureAlphaMod(t.ptr, alpha); result != 0 {
		return getError()
	}
	return nil
}

// GetAlphaMod gets the additional alpha value multiplied into render copy operations.
func (t *Texture) GetAlphaMod() (uint8, error) {
	clearError()
	var alpha uint8
	if result := sdl_GetTextureAlphaMod(t.ptr, &alpha); result != 0 {
		return 0, getError()
	}
	return alpha, nil
}

// SetBlendMode sets the blend mode for a texture.
func (t *Texture) SetBlendMode(blendMode int32) error {
	clearError()
	if result := sdl_SetTextureBlendMode(t.ptr, blendMode); result != 0 {
		return getError()
	}
	return nil
}

// GetBlendMode gets the blend mode for a texture.
func (t *Texture) GetBlendMode() (int32, error) {
	clearError()
	var blendMode int32
	if result := sdl_GetTextureBlendMode(t.ptr, &blendMode); result != 0 {
		return 0, getError()
	}
	return blendMode, nil
}

// RegisterAllFunctions registers all SDL3 function pointers
func RegisterAllFunctions() error {
	// Register core subsystems step by step with error checking
	if err := registerRendererFunctions(); err != nil {
		return fmt.Errorf("failed to register renderer functions: %v", err)
	}
	
	if err := registerWindowFunctions(); err != nil {
		return fmt.Errorf("failed to register window functions: %v", err)
	}
	
	if err := registerEventFunctions(); err != nil {
		return fmt.Errorf("failed to register event functions: %v", err) 
	}
	// if err := registerAudioFunctions(); err != nil {
	//     return fmt.Errorf("failed to register audio functions: %v", err)
	// }
	// if err := registerIOFunctions(); err != nil {
	//     return fmt.Errorf("failed to register IO functions: %v", err)
	// }
	
	return nil
}