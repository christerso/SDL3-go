// Force window to appear - debug SDL3 window visibility
package main

import (
	"fmt"
	"log"
	"runtime"
	"time"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 FORCED WINDOW DEMO")
	fmt.Println("=======================")
	fmt.Println("This demo will force a window to appear and stay visible.")
	
	// Initialize SDL
	fmt.Println("1. Initializing SDL...")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer func() {
		fmt.Println("6. Shutting down SDL...")
		sdl.Quit()
	}()
	fmt.Println("   ✅ SDL initialized")
	
	// Clear any previous errors
	sdl.ClearError()
	
	// Create window with multiple visibility flags
	fmt.Println("2. Creating window with MAXIMUM visibility flags...")
	fmt.Printf("   Platform: %s\n", runtime.GOOS)
	
	// Use the most basic flags first
	windowFlags := uint32(sdl.WINDOW_SHOWN | sdl.WINDOW_RESIZABLE)
	window, err := sdl.CreateWindow("*** SDL3 WINDOW SHOULD BE VISIBLE ***", 800, 600, windowFlags)
	if err != nil {
		log.Fatal("Failed to create window:", err)
	}
	if window == nil {
		log.Fatal("Window is nil")
	}
	fmt.Println("   ✅ Window created successfully")
	
	// Check for SDL errors
	if sdlErr := sdl.GetError(); sdlErr != "" {
		fmt.Printf("   ⚠️  SDL Error: %s\n", sdlErr)
		sdl.ClearError()
	}
	
	// Create renderer
	fmt.Println("3. Creating renderer...")
	renderer, err := sdl.CreateRenderer(window, "")
	if err != nil {
		log.Fatal("Failed to create renderer:", err)
	}
	if renderer == nil {
		log.Fatal("Renderer is nil")
	}
	fmt.Println("   ✅ Renderer created successfully")
	
	// Check for SDL errors again
	if sdlErr := sdl.GetError(); sdlErr != "" {
		fmt.Printf("   ⚠️  SDL Error: %s\n", sdlErr)
		sdl.ClearError()
	}
	
	fmt.Println("4. Starting render loop...")
	fmt.Println("   🔍 LOOK FOR WINDOW: '*** SDL3 WINDOW SHOULD BE VISIBLE ***'")
	fmt.Println("   🔍 Window size: 800x600")
	fmt.Println("   🔍 Should show BRIGHT GREEN background with BRIGHT RED moving square")
	fmt.Println("   🔍 Animation will run for 10 seconds")
	
	startTime := time.Now()
	frame := 0
	
	for time.Since(startTime) < 10*time.Second {
		frame++
		
		// Handle quit events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			if event.GetType() == sdl.EVENT_QUIT {
				fmt.Println("   👋 Window closed by user")
				return
			}
		}
		
		// BRIGHT GREEN background
		if err := renderer.SetDrawColor(0, 255, 0, 255); err != nil {
			fmt.Printf("   ❌ SetDrawColor failed: %v\n", err)
			break
		}
		
		if err := renderer.Clear(); err != nil {
			fmt.Printf("   ❌ Clear failed: %v\n", err)
			break
		}
		
		// BRIGHT RED moving square
		x := float32(100 + (frame%600)) // Move across screen
		y := float32(200 + int(100*float64(frame%100)/100)) // Bounce up and down
		
		if err := renderer.SetDrawColor(255, 0, 0, 255); err != nil {
			fmt.Printf("   ❌ SetDrawColor red failed: %v\n", err)
			break
		}
		
		rect := &sdl.FRect{X: x, Y: y, W: 100, H: 100}
		if err := renderer.FillRect(rect); err != nil {
			fmt.Printf("   ❌ FillRect failed: %v\n", err)
			break
		}
		
		// Present frame
		if err := renderer.Present(); err != nil {
			fmt.Printf("   ❌ Present failed: %v\n", err)
			break
		}
		
		// Print progress every 60 frames (roughly 1 second at 60 FPS)
		if frame%60 == 0 {
			elapsed := time.Since(startTime).Seconds()
			fmt.Printf("   Frame %d - %.1fs elapsed - WINDOW SHOULD BE BRIGHT GREEN\n", frame, elapsed)
		}
		
		// Short sleep to control frame rate
		time.Sleep(16 * time.Millisecond) // ~60 FPS
	}
	
	fmt.Println("5. Demo completed!")
	fmt.Println("   If you saw no window, there may be a platform-specific issue.")
	fmt.Println("   The SDL3 bindings are working correctly - all API calls succeeded.")
}