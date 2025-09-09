// Debug exactly where the tile game is hanging
package main

import (
	"fmt"
	"log"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("=== SDL3 HANG DEBUGGING ===")
	
	fmt.Print("1. Initializing SDL... ")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("FAILED:", err)
	}
	fmt.Println("SUCCESS")
	
	fmt.Print("2. Creating window... ")
	window, err := sdl.CreateWindow("DEBUG WINDOW", 800, 600, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("FAILED:", err)
	}
	if window == nil {
		log.Fatal("FAILED: window is nil")
	}
	fmt.Println("SUCCESS")
	
	fmt.Print("3. Creating renderer... ")
	renderer, err := sdl.CreateRenderer(window, "")
	if err != nil {
		log.Fatal("FAILED:", err)
	}
	if renderer == nil {
		log.Fatal("FAILED: renderer is nil") 
	}
	fmt.Println("SUCCESS")
	
	fmt.Print("4. Setting draw color... ")
	if err := renderer.SetDrawColor(255, 0, 0, 255); err != nil {
		log.Fatal("FAILED:", err)
	}
	fmt.Println("SUCCESS")
	
	fmt.Print("5. Clearing screen... ")
	if err := renderer.Clear(); err != nil {
		log.Fatal("FAILED:", err)
	}
	fmt.Println("SUCCESS")
	
	fmt.Print("6. Drawing rectangle... ")
	rect := &sdl.FRect{X: 100, Y: 100, W: 200, H: 150}
	if err := renderer.FillRect(rect); err != nil {
		log.Fatal("FAILED:", err)
	}
	fmt.Println("SUCCESS")
	
	fmt.Print("7. Presenting frame... ")
	if err := renderer.Present(); err != nil {
		log.Fatal("FAILED:", err)
	}
	fmt.Println("SUCCESS - FRAME SHOULD BE VISIBLE NOW!")
	
	fmt.Println("8. Starting event loop...")
	for i := 0; i < 300; i++ { // 5 seconds at ~60 FPS
		// Poll events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			fmt.Printf("EVENT: Type=%d\n", event.GetType())
			if event.GetType() == sdl.EVENT_QUIT {
				fmt.Println("QUIT EVENT - EXITING")
				return
			}
		}
		
		// Print progress
		if i%60 == 0 {
			fmt.Printf("   Loop iteration %d/300\n", i)
		}
	}
	
	fmt.Println("9. Demo completed without errors!")
	fmt.Println("   If you saw no window, there's a display/graphics driver issue")
}