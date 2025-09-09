// Working SDL3 demo using minimal function set
package main

import (
	"fmt"
	"log"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 Working Demo")
	fmt.Println("=================")
	fmt.Println("Press ESC to quit")
	
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()
	
	// Register minimal functions needed for demo
	if err := sdl.RegisterMinimalFunctions(); err != nil {
		log.Fatal("Failed to register functions:", err)
	}
	
	// Create window using minimal function
	window, err := sdl.CreateWindowMinimal("SDL3 Working Demo", 800, 600, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("Failed to create window:", err)
	}
	defer window.Destroy()
	
	// Create renderer using minimal function
	renderer, err := sdl.CreateRendererMinimal(window)
	if err != nil {
		log.Fatal("Failed to create renderer:", err)
	}
	defer renderer.Destroy()
	
	// Game state
	playerX, playerY := float32(400), float32(300)
	tileSize := float32(32)
	
	fmt.Println("Use arrow keys to move the red square!")
	fmt.Println("Press ESC to quit")
	
	// Main loop
	running := true
	for running {
		// Handle events using minimal function
		for event := sdl.PollEventMinimal(); event != nil; event = sdl.PollEventMinimal() {
			switch event.GetType() {
			case sdl.EVENT_QUIT:
				running = false
			case sdl.EVENT_KEY_DOWN:
				keyEvent := event.AsKeyboardEvent()
				if keyEvent != nil && keyEvent.State == sdl.PRESSED && keyEvent.Repeat == 0 {
					switch keyEvent.Keysym.Keycode {
					case 0x4000004F: // SDLK_RIGHT
						playerX += tileSize
						if playerX > 800-tileSize { playerX = 800-tileSize }
					case 0x40000050: // SDLK_LEFT
						playerX -= tileSize
						if playerX < 0 { playerX = 0 }
					case 0x40000052: // SDLK_UP
						playerY -= tileSize
						if playerY < 0 { playerY = 0 }
					case 0x40000051: // SDLK_DOWN
						playerY += tileSize
						if playerY > 600-tileSize { playerY = 600-tileSize }
					case 0x1B: // SDLK_ESCAPE
						running = false
					}
				}
			}
		}
		
		// Clear screen with blue
		renderer.SetDrawColorMinimal(0, 100, 200, 255)
		renderer.ClearMinimal()
		
		// Draw player (red square)
		renderer.SetDrawColorMinimal(255, 0, 0, 255)
		playerRect := &sdl.FRect{
			X: playerX,
			Y: playerY,
			W: tileSize,
			H: tileSize,
		}
		renderer.FillRectMinimal(playerRect)
		
		// Present frame
		renderer.PresentMinimal()
	}
	
	fmt.Println("Demo completed successfully!")
}