// Simple window demo that stays open and responds to input
package main

import (
	"fmt"
	"log"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 Simple Window Demo")
	fmt.Println("=======================")
	fmt.Println("A window will open with a red square.")
	fmt.Println("Press ESC or close the window to quit.")
	
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()
	
	// Create window
	window, err := sdl.CreateWindow("SDL3 Simple Demo - Press ESC to quit", 800, 600, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("Failed to create window:", err)
	}
	defer func() {
		if window != nil {
			window.Destroy()
		}
	}()
	
	// Create renderer
	renderer, err := sdl.CreateRenderer(window, "")
	if err != nil {
		log.Fatal("Failed to create renderer:", err)
	}
	defer func() {
		if renderer != nil {
			renderer.Destroy()
		}
	}()
	
	fmt.Println("✅ Window created! Look for the SDL3 window.")
	
	// Main loop
	running := true
	for running {
		// Handle events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch event.GetType() {
			case sdl.EVENT_QUIT:
				fmt.Println("Quit event - closing window")
				running = false
			case sdl.EVENT_KEY_DOWN:
				keyEvent := event.AsKeyboardEvent()
				if keyEvent != nil && keyEvent.Keysym.Keycode == 0x1B { // ESC
					fmt.Println("ESC pressed - quitting")
					running = false
				}
			}
		}
		
		// Render frame
		
		// Clear with blue background
		renderer.SetDrawColor(0, 100, 200, 255)
		renderer.Clear()
		
		// Draw red square in center
		renderer.SetDrawColor(255, 0, 0, 255)
		rect := &sdl.FRect{X: 350, Y: 250, W: 100, H: 100}
		renderer.FillRect(rect)
		
		// Draw white border around the square
		renderer.SetDrawColor(255, 255, 255, 255)
		borderRect := &sdl.FRect{X: 348, Y: 248, W: 104, H: 104}
		renderer.DrawRect(borderRect)
		
		// Present the frame
		renderer.Present()
	}
	
	fmt.Println("Demo ended successfully!")
}