// Tile-based game example using SDL3 Go bindings
// A simple game where you control a player (box) moving through rooms with arrow keys
package main

import (
	"fmt"
	"log"

	sdl "github.com/christerso/SDL3-go"
)

const (
	WINDOW_WIDTH  = 800
	WINDOW_HEIGHT = 600
	TILE_SIZE     = 32
	MAP_WIDTH     = 25  // 25 * 32 = 800
	MAP_HEIGHT    = 18  // 18 * 32 = 576 (leaving some space for UI)
)

// Tile types
const (
	TILE_EMPTY = iota
	TILE_WALL
	TILE_FLOOR
	TILE_DOOR
	TILE_PLAYER
)

// Colors for different tile types
var tileColors = map[int]sdl.Color{
	TILE_EMPTY:  {0, 0, 0, 255},       // Black
	TILE_WALL:   {139, 69, 19, 255},   // Brown
	TILE_FLOOR:  {245, 245, 220, 255}, // Beige
	TILE_DOOR:   {160, 82, 45, 255},   // Saddle brown
	TILE_PLAYER: {255, 0, 0, 255},     // Red
}

// Player represents the player character
type Player struct {
	X         int
	Y         int
	PrevX     int
	PrevY     int
	CurrentRoom int
}

// Room represents a game room/level
type Room struct {
	ID    int
	Name  string
	Map   [MAP_HEIGHT][MAP_WIDTH]int
	Doors []Door
}

// Door represents a connection between rooms
type Door struct {
	X          int
	Y          int
	TargetRoom int
	TargetX    int
	TargetY    int
}

// Game represents the main game state
type Game struct {
	Player   Player
	Rooms    []Room
	Renderer *sdl.Renderer
	Running  bool
}

// Initialize game rooms with simple layouts
func (g *Game) initRooms() {
	// Room 0: Starting room
	room0 := Room{
		ID:   0,
		Name: "Starting Room",
		Doors: []Door{
			{X: 24, Y: 9, TargetRoom: 1, TargetX: 1, TargetY: 9},  // Exit to east
			{X: 12, Y: 0, TargetRoom: 2, TargetX: 12, TargetY: 17}, // Exit to north
		},
	}
	
	// Create walls around the room
	for x := 0; x < MAP_WIDTH; x++ {
		room0.Map[0][x] = TILE_WALL    // Top wall
		room0.Map[MAP_HEIGHT-1][x] = TILE_WALL // Bottom wall
	}
	for y := 0; y < MAP_HEIGHT; y++ {
		room0.Map[y][0] = TILE_WALL           // Left wall
		room0.Map[y][MAP_WIDTH-1] = TILE_WALL // Right wall
	}
	
	// Fill interior with floor
	for y := 1; y < MAP_HEIGHT-1; y++ {
		for x := 1; x < MAP_WIDTH-1; x++ {
			room0.Map[y][x] = TILE_FLOOR
		}
	}
	
	// Add doors
	room0.Map[9][24] = TILE_DOOR  // East door
	room0.Map[0][12] = TILE_DOOR  // North door
	
	// Add some interior walls for decoration
	for i := 3; i < 8; i++ {
		room0.Map[3][i] = TILE_WALL
		room0.Map[5][i] = TILE_WALL
	}
	
	// Room 1: Eastern room
	room1 := Room{
		ID:   1,
		Name: "Eastern Chamber",
		Doors: []Door{
			{X: 0, Y: 9, TargetRoom: 0, TargetX: 23, TargetY: 9},   // Back to room 0
			{X: 12, Y: 17, TargetRoom: 3, TargetX: 12, TargetY: 1}, // South exit
		},
	}
	
	// Create L-shaped room
	for x := 0; x < MAP_WIDTH; x++ {
		room1.Map[0][x] = TILE_WALL
		room1.Map[MAP_HEIGHT-1][x] = TILE_WALL
	}
	for y := 0; y < MAP_HEIGHT; y++ {
		room1.Map[y][0] = TILE_WALL
		room1.Map[y][MAP_WIDTH-1] = TILE_WALL
	}
	
	// Fill with floor
	for y := 1; y < MAP_HEIGHT-1; y++ {
		for x := 1; x < MAP_WIDTH-1; x++ {
			room1.Map[y][x] = TILE_FLOOR
		}
	}
	
	// Add doors
	room1.Map[9][0] = TILE_DOOR   // West door
	room1.Map[17][12] = TILE_DOOR // South door
	
	// Add decorative walls
	for i := 10; i < 15; i++ {
		room1.Map[i][10] = TILE_WALL
		room1.Map[i][15] = TILE_WALL
	}
	
	// Room 2: Northern room
	room2 := Room{
		ID:   2,
		Name: "Northern Hall",
		Doors: []Door{
			{X: 12, Y: 17, TargetRoom: 0, TargetX: 12, TargetY: 1}, // Back to room 0
		},
	}
	
	// Create corridor-like room
	for x := 0; x < MAP_WIDTH; x++ {
		room2.Map[0][x] = TILE_WALL
		room2.Map[MAP_HEIGHT-1][x] = TILE_WALL
	}
	for y := 0; y < MAP_HEIGHT; y++ {
		room2.Map[y][0] = TILE_WALL
		room2.Map[y][MAP_WIDTH-1] = TILE_WALL
	}
	
	// Fill with floor
	for y := 1; y < MAP_HEIGHT-1; y++ {
		for x := 1; x < MAP_WIDTH-1; x++ {
			room2.Map[y][x] = TILE_FLOOR
		}
	}
	
	// Add door
	room2.Map[17][12] = TILE_DOOR
	
	// Add pillars
	room2.Map[5][8] = TILE_WALL
	room2.Map[5][16] = TILE_WALL
	room2.Map[12][8] = TILE_WALL
	room2.Map[12][16] = TILE_WALL
	
	// Room 3: Southern room
	room3 := Room{
		ID:   3,
		Name: "Southern Vault",
		Doors: []Door{
			{X: 12, Y: 0, TargetRoom: 1, TargetX: 12, TargetY: 16}, // Back to room 1
		},
	}
	
	// Create treasure room
	for x := 0; x < MAP_WIDTH; x++ {
		room3.Map[0][x] = TILE_WALL
		room3.Map[MAP_HEIGHT-1][x] = TILE_WALL
	}
	for y := 0; y < MAP_HEIGHT; y++ {
		room3.Map[y][0] = TILE_WALL
		room3.Map[y][MAP_WIDTH-1] = TILE_WALL
	}
	
	// Fill with floor
	for y := 1; y < MAP_HEIGHT-1; y++ {
		for x := 1; x < MAP_WIDTH-1; x++ {
			room3.Map[y][x] = TILE_FLOOR
		}
	}
	
	// Add door
	room3.Map[0][12] = TILE_DOOR
	
	// Add treasure chamber in center
	for x := 9; x < 16; x++ {
		room3.Map[7][x] = TILE_WALL
		room3.Map[11][x] = TILE_WALL
	}
	for y := 7; y < 12; y++ {
		room3.Map[y][9] = TILE_WALL
		room3.Map[y][15] = TILE_WALL
	}
	
	g.Rooms = []Room{room0, room1, room2, room3}
}

// Check if a position is walkable
func (g *Game) isWalkable(x, y int, roomID int) bool {
	if x < 0 || x >= MAP_WIDTH || y < 0 || y >= MAP_HEIGHT {
		return false
	}
	
	tile := g.Rooms[roomID].Map[y][x]
	return tile == TILE_FLOOR || tile == TILE_DOOR
}

// Handle player movement
func (g *Game) movePlayer(dx, dy int) {
	newX := g.Player.X + dx
	newY := g.Player.Y + dy
	
	// Check if the new position is walkable
	if g.isWalkable(newX, newY, g.Player.CurrentRoom) {
		g.Player.PrevX = g.Player.X
		g.Player.PrevY = g.Player.Y
		g.Player.X = newX
		g.Player.Y = newY
		
		// Check if player stepped on a door
		if g.Rooms[g.Player.CurrentRoom].Map[newY][newX] == TILE_DOOR {
			g.handleDoorTransition(newX, newY)
		}
	}
}

// Handle door transitions between rooms
func (g *Game) handleDoorTransition(x, y int) {
	currentRoom := &g.Rooms[g.Player.CurrentRoom]
	
	for _, door := range currentRoom.Doors {
		if door.X == x && door.Y == y {
			g.Player.CurrentRoom = door.TargetRoom
			g.Player.X = door.TargetX
			g.Player.Y = door.TargetY
			fmt.Printf("Entered %s\n", g.Rooms[g.Player.CurrentRoom].Name)
			break
		}
	}
}

// Render the game
func (g *Game) render() error {
	// Clear screen with black
	if err := g.Renderer.SetDrawColor(0, 0, 0, 255); err != nil {
		return err
	}
	if err := g.Renderer.Clear(); err != nil {
		return err
	}
	
	// Render current room
	currentRoom := &g.Rooms[g.Player.CurrentRoom]
	for y := 0; y < MAP_HEIGHT; y++ {
		for x := 0; x < MAP_WIDTH; x++ {
			tileType := currentRoom.Map[y][x]
			
			// Skip empty tiles
			if tileType == TILE_EMPTY {
				continue
			}
			
			// Get tile color
			color := tileColors[tileType]
			if err := g.Renderer.SetDrawColor(color.R, color.G, color.B, color.A); err != nil {
				return err
			}
			
			// Draw tile
			rect := &sdl.FRect{
				X: float32(x * TILE_SIZE),
				Y: float32(y * TILE_SIZE),
				W: TILE_SIZE,
				H: TILE_SIZE,
			}
			if err := g.Renderer.FillRect(rect); err != nil {
				return err
			}
		}
	}
	
	// Render player
	playerColor := tileColors[TILE_PLAYER]
	if err := g.Renderer.SetDrawColor(playerColor.R, playerColor.G, playerColor.B, playerColor.A); err != nil {
		return err
	}
	
	playerRect := &sdl.FRect{
		X: float32(g.Player.X * TILE_SIZE),
		Y: float32(g.Player.Y * TILE_SIZE),
		W: TILE_SIZE,
		H: TILE_SIZE,
	}
	if err := g.Renderer.FillRect(playerRect); err != nil {
		return err
	}
	
	// Draw room name (simple text using rectangles)
	if err := g.renderText(g.Rooms[g.Player.CurrentRoom].Name, 10, WINDOW_HEIGHT-50); err != nil {
		return err
	}
	
	// Present the frame
	return g.Renderer.Present()
}

// Simple text rendering using rectangles (placeholder for actual text rendering)
func (g *Game) renderText(text string, x, y int) error {
	// Set color to white for text
	if err := g.Renderer.SetDrawColor(255, 255, 255, 255); err != nil {
		return err
	}
	
	// Draw simple rectangle as text placeholder
	rect := &sdl.FRect{
		X: float32(x),
		Y: float32(y),
		W: float32(len(text) * 8), // 8 pixels per character
		H: 16,
	}
	return g.Renderer.DrawRect(rect)
}

// Handle input events
func (g *Game) handleEvent(event *sdl.Event) {
	switch event.GetType() {
	case sdl.EVENT_QUIT:
		g.Running = false
		
	case sdl.EVENT_KEY_DOWN:
		keyEvent := event.AsKeyboardEvent()
		if keyEvent != nil && keyEvent.State == sdl.PRESSED && keyEvent.Repeat == 0 {
			switch keyEvent.Keysym.Keycode {
			case 0x4000004F: // SDLK_RIGHT - move right
				g.movePlayer(1, 0)
			case 0x40000050: // SDLK_LEFT - move left
				g.movePlayer(-1, 0)
			case 0x40000052: // SDLK_UP - move up
				g.movePlayer(0, -1)
			case 0x40000051: // SDLK_DOWN - move down
				g.movePlayer(0, 1)
			case 0x1B: // SDLK_ESCAPE - quit
				g.Running = false
			}
		}
	}
}

// Main game loop
func (g *Game) run() error {
	for g.Running {
		// Handle events
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			g.handleEvent(event)
		}
		
		// Render
		if err := g.render(); err != nil {
			return fmt.Errorf("render error: %v", err)
		}
	}
	
	return nil
}

func main() {
	fmt.Println("SDL3 Tile Game Example")
	fmt.Println("======================")
	fmt.Println("Controls:")
	fmt.Println("  Arrow Keys - Move player")
	fmt.Println("  Escape     - Quit")
	fmt.Println()
	
	fmt.Println("DEBUG: Starting SDL initialization...")
	
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()
	
	fmt.Println("DEBUG: SDL initialized, creating window and renderer together...")
	
	// Create window and renderer together - more reliable in SDL3
	window, renderer, err := sdl.CreateWindowAndRendererMinimal("SDL3 Tile Game", WINDOW_WIDTH, WINDOW_HEIGHT, sdl.WINDOW_SHOWN)
	if err != nil {
		log.Fatal("Failed to create window and renderer:", err)
	}
	defer window.Destroy()
	defer renderer.Destroy()
	
	fmt.Println("DEBUG: Window and renderer created successfully!")
	
	fmt.Println("DEBUG: About to initialize game struct...")
	
	// Initialize game
	game := &Game{
		Player: Player{
			X:           12,
			Y:           9,
			CurrentRoom: 0,
		},
		Renderer: renderer,
		Running:  true,
	}
	
	fmt.Println("DEBUG: Game struct created, initializing rooms...")
	
	// Initialize rooms
	game.initRooms()
	
	fmt.Println("DEBUG: Rooms initialized successfully!")
	fmt.Printf("Starting in %s\n", game.Rooms[game.Player.CurrentRoom].Name)
	
	// Run game loop
	if err := game.run(); err != nil {
		log.Fatal("Game error:", err)
	}
	
	fmt.Println("Game exited successfully")
}