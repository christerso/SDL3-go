// Force a visible window using every possible method
package main

import (
	"fmt"
	"log"
	"time"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("=== FORCE VISIBLE WINDOW ===")
	fmt.Println("Using EVERY method to make window visible")
	
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()
	
	// Try CreateWindowAndRenderer
	fmt.Println("Creating window with CreateWindowAndRenderer...")
	window, renderer, err := sdl.CreateWindowAndRendererMinimal(
		"*** VISIBLE WINDOW TEST ***", 800, 600, 
		sdl.WINDOW_SHOWN|sdl.WINDOW_RESIZABLE|sdl.WINDOW_ALWAYS_ON_TOP)
	if err != nil {
		log.Fatal("Failed to create window and renderer:", err)
	}
	
	fmt.Println("Window created - starting render loop with BRIGHT COLORS")
	
	// Render bright flashing colors to make it obvious
	colors := [][]uint8{
		{255, 0, 0, 255},   // Bright Red
		{0, 255, 0, 255},   // Bright Green  
		{0, 0, 255, 255},   // Bright Blue
		{255, 255, 0, 255}, // Bright Yellow
		{255, 0, 255, 255}, // Bright Magenta
		{0, 255, 255, 255}, // Bright Cyan
		{255, 255, 255, 255}, // White
	}
	
	for i := 0; i < 7*60; i++ { // 7 seconds of flashing colors at 60 FPS
		// Check for events (especially window close)
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			fmt.Printf("EVENT: Type %d\n", event.GetType())
			if event.GetType() == sdl.EVENT_QUIT {
				fmt.Println("Window closed - SUCCESS! Window was visible!")
				return
			}
			if event.GetType() == sdl.EVENT_KEY_DOWN {
				fmt.Println("Key pressed - SUCCESS! Window has focus!")
			}
		}
		
		// Flash different colors every 60 frames
		colorIndex := (i / 60) % len(colors)
		color := colors[colorIndex]
		
		renderer.SetDrawColor(color[0], color[1], color[2], color[3])
		renderer.Clear()
		
		// Draw a large moving rectangle
		x := float32(50 + (i%700))
		y := float32(50 + ((i/2)%500))
		rect := &sdl.FRect{X: x, Y: y, W: 100, H: 100}
		
		// Use contrasting color for rectangle
		contrastColor := colors[(colorIndex+3)%len(colors)]
		renderer.SetDrawColor(contrastColor[0], contrastColor[1], contrastColor[2], contrastColor[3])
		renderer.FillRect(rect)
		
		renderer.Present()
		
		// Status every second
		if i%60 == 0 {
			colorName := []string{"RED", "GREEN", "BLUE", "YELLOW", "MAGENTA", "CYAN", "WHITE"}[colorIndex]
			fmt.Printf("Second %d - Background: %s - WINDOW SHOULD BE FLASHING %s\n", 
				i/60+1, colorName, colorName)
		}
		
		// Small delay for ~60 FPS
		time.Sleep(16 * time.Millisecond)
	}
	
	fmt.Println("If you saw no flashing window, there's a fundamental Windows/SDL3 issue")
	fmt.Println("Try: Check taskbar, ALT+TAB, different monitor, or graphics driver update")
}