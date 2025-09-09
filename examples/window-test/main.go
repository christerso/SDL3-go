// Test if SDL3 window actually exists and force it visible
package main

import (
	"fmt"
	"log"
	"syscall"
	"time"
	"unsafe"

	sdl "github.com/christerso/SDL3-go"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	findWindowW             = user32.NewProc("FindWindowW")
	setForegroundWindow     = user32.NewProc("SetForegroundWindow")
	showWindow              = user32.NewProc("ShowWindow")
	setWindowPos            = user32.NewProc("SetWindowPos")
	getWindowRect           = user32.NewProc("GetWindowRect")
)

const (
	SW_SHOW       = 5
	SW_RESTORE    = 9
	SW_MAXIMIZE   = 3
	HWND_TOP      = 0
	SWP_SHOWWINDOW = 0x0040
)

func findSDLWindow() uintptr {
	// Try to find SDL window by title
	title, _ := syscall.UTF16PtrFromString("SDL3 Window Test")
	ret, _, _ := findWindowW.Call(0, uintptr(unsafe.Pointer(title)))
	return ret
}

func forceWindowVisible(hwnd uintptr) {
	if hwnd != 0 {
		fmt.Printf("Found window handle: 0x%x\n", hwnd)
		
		// Try every method to make it visible
		showWindow.Call(hwnd, SW_RESTORE)
		showWindow.Call(hwnd, SW_SHOW)
		setForegroundWindow.Call(hwnd)
		
		// Move to visible area
		setWindowPos.Call(hwnd, HWND_TOP, 100, 100, 800, 600, SWP_SHOWWINDOW)
		
		// Check window rect
		var rect [4]int32
		getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect[0])))
		fmt.Printf("Window rect: [%d,%d,%d,%d]\n", rect[0], rect[1], rect[2], rect[3])
	} else {
		fmt.Println("No SDL window found by title")
	}
}

func main() {
	fmt.Println("=== SDL3 WINDOW EXISTENCE TEST ===")
	
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("SDL Init failed:", err)
	}
	defer sdl.Quit()
	
	// Create window
	fmt.Println("Creating SDL3 window...")
	window, renderer, err := sdl.CreateWindowAndRendererMinimal("SDL3 Window Test", 800, 600, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("Window creation failed:", err)
	}
	defer renderer.Destroy()
	defer window.Destroy()
	
	fmt.Println("SDL3 reports window created successfully")
	
	// Check if window actually exists using Windows API
	fmt.Println("Checking if window exists in Windows...")
	time.Sleep(100 * time.Millisecond) // Give window time to appear
	
	hwnd := findSDLWindow()
	forceWindowVisible(hwnd)
	
	// Render bright colors and check for visibility
	fmt.Println("Rendering bright test pattern...")
	
	for i := 0; i < 300; i++ { // 5 seconds
		// Pump events to process Windows messages
		sdl.PollEvent() // This calls PumpEvents internally
		
		// Flash bright colors
		colors := [3]uint8{255, 0, 0}
		if i%30 < 10 {
			colors = [3]uint8{0, 255, 0}
		} else if i%30 < 20 {
			colors = [3]uint8{0, 0, 255}
		}
		
		renderer.SetDrawColor(colors[0], colors[1], colors[2], 255)
		renderer.Clear()
		
		// Draw large rectangle
		rect := &sdl.FRect{X: 100, Y: 100, W: 600, H: 400}
		renderer.FillRect(rect)
		
		renderer.Present()
		
		// Check for window every second
		if i%60 == 0 {
			hwnd2 := findSDLWindow()
			fmt.Printf("Second %d - Window handle: 0x%x\n", i/60, hwnd2)
			if hwnd2 != 0 {
				forceWindowVisible(hwnd2)
			}
		}
		
		time.Sleep(16 * time.Millisecond)
	}
	
	fmt.Println("Test completed")
	
	// Final window check
	hwndFinal := findSDLWindow()
	fmt.Printf("Final window handle: 0x%x\n", hwndFinal)
	if hwndFinal == 0 {
		fmt.Println("PROBLEM: No SDL window exists in Windows - SDL3 window creation failed")
	} else {
		fmt.Println("SUCCESS: SDL3 window exists but may have visibility issues")
	}
}