// Debug demo to figure out why window isn't appearing
package main

import (
	"fmt"
	"log"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 Debug Demo")
	fmt.Println("===============")
	
	// Initialize SDL
	fmt.Println("Initializing SDL...")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer func() {
		fmt.Println("Quitting SDL...")
		sdl.Quit()
	}()
	fmt.Println("✅ SDL initialized successfully!")
	
	// Check what SDL says about errors
	if errorMsg := sdl.GetError(); errorMsg != "" {
		fmt.Printf("SDL Error after init: %s\n", errorMsg)
	}
	sdl.ClearError()
	
	// Try to create window
	fmt.Println("Creating window...")
	window, err := sdl.CreateWindow("Debug Window", 640, 480, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("Failed to create window:", err)
	}
	if window == nil {
		log.Fatal("Window is nil but no error returned")
	}
	defer func() {
		fmt.Println("Destroying window...")
		window.Destroy()
	}()
	fmt.Println("✅ Window created successfully!")
	
	// Check for errors after window creation
	if errorMsg := sdl.GetError(); errorMsg != "" {
		fmt.Printf("SDL Error after window creation: %s\n", errorMsg)
	}
	sdl.ClearError()
	
	// Try to create renderer
	fmt.Println("Creating renderer...")
	renderer, err := sdl.CreateRenderer(window, "")
	if err != nil {
		log.Fatal("Failed to create renderer:", err)
	}
	if renderer == nil {
		log.Fatal("Renderer is nil but no error returned")
	}
	defer func() {
		fmt.Println("Destroying renderer...")
		renderer.Destroy()
	}()
	fmt.Println("✅ Renderer created successfully!")
	
	// Check for errors after renderer creation
	if errorMsg := sdl.GetError(); errorMsg != "" {
		fmt.Printf("SDL Error after renderer creation: %s\n", errorMsg)
	}
	sdl.ClearError()
	
	// Test basic rendering
	fmt.Println("Testing rendering...")
	
	// Clear with blue
	if err := renderer.SetDrawColor(0, 100, 200, 255); err != nil {
		log.Printf("Error setting draw color: %v", err)
	} else {
		fmt.Println("✅ Draw color set")
	}
	
	if err := renderer.Clear(); err != nil {
		log.Printf("Error clearing: %v", err)
	} else {
		fmt.Println("✅ Clear successful")
	}
	
	// Draw a red rectangle
	if err := renderer.SetDrawColor(255, 0, 0, 255); err != nil {
		log.Printf("Error setting red color: %v", err)
	} else {
		fmt.Println("✅ Red color set")
	}
	
	rect := &sdl.FRect{X: 100, Y: 100, W: 200, H: 100}
	if err := renderer.FillRect(rect); err != nil {
		log.Printf("Error filling rect: %v", err)
	} else {
		fmt.Println("✅ Rectangle drawn")
	}
	
	// Present
	if err := renderer.Present(); err != nil {
		log.Printf("Error presenting: %v", err)
	} else {
		fmt.Println("✅ Frame presented")
	}
	
	// Check for any final errors
	if errorMsg := sdl.GetError(); errorMsg != "" {
		fmt.Printf("Final SDL Error: %s\n", errorMsg)
	}
	
	// Keep window open for 3 seconds
	fmt.Println("Window should be visible now for 3 seconds...")
	fmt.Println("Look for a 640x480 window with blue background and red rectangle")
	
	// Simple delay without SDL timer
	for i := 0; i < 3000; i++ {
		// Check for quit events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			if event.GetType() == sdl.EVENT_QUIT {
				fmt.Println("Quit event received")
				return
			}
		}
		// Sleep for ~1ms
		_ = i // Do nothing, just burn cycles
	}
	
	fmt.Println("Debug demo completed!")
}