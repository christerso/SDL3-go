// Basic SDL3 example - opens a window and handles events
package main

import (
	"fmt"
	"log"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 Basic Example")
	fmt.Println("Press ESC to quit")
	
	// Initialize SDL with video subsystem
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()
	
	// Create a window
	window, err := sdl.CreateWindow("SDL3 Basic Example", 800, 600, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("Failed to create window:", err)
	}
	defer window.Destroy()
	
	// Create a renderer
	renderer, err := sdl.CreateRenderer(window, "")
	if err != nil {
		log.Fatal("Failed to create renderer:", err)
	}
	defer renderer.Destroy()
	
	// Main loop
	running := true
	for running {
		// Handle events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch event.GetType() {
			case sdl.EVENT_QUIT:
				running = false
			case sdl.EVENT_KEY_DOWN:
				keyEvent := event.AsKeyboardEvent()
				if keyEvent != nil && keyEvent.Keysym.Keycode == 0x1B { // Escape key
					running = false
				}
			}
		}
		
		// Clear screen with blue
		renderer.SetDrawColor(0, 100, 200, 255)
		renderer.Clear()
		
		// Draw a red rectangle
		renderer.SetDrawColor(255, 0, 0, 255)
		rect := &sdl.FRect{X: 300, Y: 250, W: 200, H: 100}
		renderer.FillRect(rect)
		
		// Present the frame
		renderer.Present()
	}
	
	fmt.Println("Goodbye!")
}