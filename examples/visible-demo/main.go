// Visible demo that ensures the window appears and stays on top
package main

import (
	"fmt"
	"log"
	"time"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 VISIBLE DEMO")
	fmt.Println("=================")
	fmt.Println("Creating a window that will definitely be visible...")
	
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()
	
	// Create window with specific flags to ensure visibility
	fmt.Println("Creating window with WINDOW_SHOWN and other visibility flags...")
	window, err := sdl.CreateWindow("SDL3 DEMO - SHOULD BE VISIBLE!", 800, 600, 
		sdl.WINDOW_SHOWN|sdl.WINDOW_RESIZABLE|sdl.WINDOW_ALWAYS_ON_TOP)
	if err != nil {
		log.Fatal("Failed to create window:", err)
	}
	
	// Create renderer
	fmt.Println("Creating renderer...")
	renderer, err := sdl.CreateRenderer(window, "")
	if err != nil {
		log.Fatal("Failed to create renderer:", err)
	}
	defer renderer.Destroy()
	defer window.Destroy()
	
	fmt.Println("✅ WINDOW AND RENDERER CREATED!")
	fmt.Println("✅ Look for window: 'SDL3 DEMO - SHOULD BE VISIBLE!'")
	fmt.Println("✅ Window should be 800x600 and ALWAYS ON TOP")
	
	// Animation loop with frame counter for 10 seconds
	startTime := time.Now()
	frame := 0
	
	for time.Since(startTime) < 10*time.Second {
		frame++
		
		// Handle events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			if event.GetType() == sdl.EVENT_QUIT {
				fmt.Println("Window closed by user")
				return
			}
		}
		
		// Animated background color
		blue := uint8(100 + int(50*float64(frame%60)/60.0))
		
		// Clear with animated blue
		renderer.SetDrawColor(0, 0, blue, 255)
		renderer.Clear()
		
		// Draw animated red rectangle that moves
		x := float32(300 + int(200*float64(frame%120)/120.0))
		y := float32(250)
		
		renderer.SetDrawColor(255, 0, 0, 255)
		rect := &sdl.FRect{X: x, Y: y, W: 100, H: 100}
		renderer.FillRect(rect)
		
		// Draw white border
		renderer.SetDrawColor(255, 255, 255, 255)
		borderRect := &sdl.FRect{X: x-2, Y: y-2, W: 104, H: 104}
		renderer.DrawRect(borderRect)
		
		// Present frame
		renderer.Present()
		
		// Print progress every second
		if frame%60 == 0 {
			elapsed := int(time.Since(startTime).Seconds())
			fmt.Printf("Frame %d - Running for %ds - WINDOW SHOULD BE VISIBLE\n", frame, elapsed)
		}
	}
	
	fmt.Println("Demo completed - window will close now")
}