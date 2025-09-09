// Proven working SDL3 demo using the existing go-sdl3 library
package main

import (
	"log"
	"github.com/Zyko0/go-sdl3/sdl"
)

func main() {
	println("WORKING SDL3 DEMO - SHOULD SHOW WINDOW")
	
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal(err)
	}
	defer sdl.Quit()

	window, renderer, err := sdl.CreateWindowAndRenderer("WORKING SDL3 WINDOW", 800, 600, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer renderer.Destroy()
	defer window.Destroy()

	println("Window created - should be visible now!")

	// Render loop
	for i := 0; i < 300; i++ {
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			if event.Type == sdl.EVENT_QUIT {
				println("Window closed by user!")
				return
			}
		}

		// Flash colors
		if i%60 < 20 {
			renderer.SetDrawColor(255, 0, 0, 255) // Red
		} else if i%60 < 40 {
			renderer.SetDrawColor(0, 255, 0, 255) // Green
		} else {
			renderer.SetDrawColor(0, 0, 255, 255) // Blue
		}
		
		renderer.Clear()
		renderer.Present()
		
		if i%60 == 0 {
			println("Frame", i, "- WINDOW SHOULD BE FLASHING COLORS")
		}
	}
	
	println("Demo completed - if you saw window, SDL3 works!")
}