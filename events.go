// Event handling for SDL3 Go bindings
package sdl

import (
	"unsafe"
)

// Event represents an SDL event
type Event struct {
	Type      uint32
	Timestamp uint64
	data      [256]byte // Maximum event size, adjust as needed
}

// Event type getters and data structures

// QuitEvent represents a quit request event
type QuitEvent struct {
	Type      uint32
	Timestamp uint64
}

// WindowEvent represents a window state change event
type WindowEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Event     int32
	Data1     int32
	Data2     int32
}

// KeyboardEvent represents a keyboard key press or release event
type KeyboardEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Which     uint32
	State     uint8
	Repeat    uint8
	Padding2  uint8
	Padding3  uint8
	Keysym    Keysym
}

// TextEditingEvent represents keyboard text editing event
type TextEditingEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Text      [32]byte
	Start     int32
	Length    int32
}

// TextInputEvent represents keyboard text input event
type TextInputEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Text      [32]byte
}

// MouseMotionEvent represents mouse motion event
type MouseMotionEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Which     uint32
	State     uint32
	X         float32
	Y         float32
	XRel      float32
	YRel      float32
}

// MouseButtonEvent represents mouse button press or release event
type MouseButtonEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Which     uint32
	Button    uint8
	State     uint8
	Clicks    uint8
	Padding   uint8
	X         float32
	Y         float32
}

// MouseWheelEvent represents mouse wheel event
type MouseWheelEvent struct {
	Type       uint32
	Timestamp  uint64
	WindowID   uint32
	Which      uint32
	X          float32
	Y          float32
	Direction  uint32
	MouseX     float32
	MouseY     float32
}

// JoyAxisEvent represents joystick axis motion event
type JoyAxisEvent struct {
	Type      uint32
	Timestamp uint64
	Which     uint32
	Axis      uint8
	Padding1  uint8
	Padding2  uint8
	Padding3  uint8
	Value     int16
	Padding4  uint16
}

// JoyBallEvent represents joystick ball motion event
type JoyBallEvent struct {
	Type      uint32
	Timestamp uint64
	Which     uint32
	Ball      uint8
	Padding1  uint8
	Padding2  uint8
	Padding3  uint8
	XRel      int16
	YRel      int16
}

// JoyHatEvent represents joystick hat position change event
type JoyHatEvent struct {
	Type      uint32
	Timestamp uint64
	Which     uint32
	Hat       uint8
	Value     uint8
	Padding1  uint8
	Padding2  uint8
}

// JoyButtonEvent represents joystick button press or release event
type JoyButtonEvent struct {
	Type      uint32
	Timestamp uint64
	Which     uint32
	Button    uint8
	State     uint8
	Padding1  uint8
	Padding2  uint8
}

// JoyDeviceEvent represents joystick device connection/disconnection event
type JoyDeviceEvent struct {
	Type      uint32
	Timestamp uint64
	Which     int32
}

// GamepadAxisEvent represents gamepad axis motion event
type GamepadAxisEvent struct {
	Type      uint32
	Timestamp uint64
	Which     uint32
	Axis      uint8
	Padding1  uint8
	Padding2  uint8
	Padding3  uint8
	Value     int16
	Padding4  uint16
}

// GamepadButtonEvent represents gamepad button press or release event
type GamepadButtonEvent struct {
	Type      uint32
	Timestamp uint64
	Which     uint32
	Button    uint8
	State     uint8
	Padding1  uint8
	Padding2  uint8
}

// GamepadDeviceEvent represents gamepad device connection/disconnection event
type GamepadDeviceEvent struct {
	Type      uint32
	Timestamp uint64
	Which     int32
}

// TouchFingerEvent represents touch finger motion event
type TouchFingerEvent struct {
	Type      uint32
	Timestamp uint64
	TouchID   int64
	FingerID  int64
	X         float32
	Y         float32
	DX        float32
	DY        float32
	Pressure  float32
	WindowID  uint32
}

// DropEvent represents file drop event
type DropEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	X         float32
	Y         float32
	Source    *byte
	Data      *byte
}

// AudioDeviceEvent represents audio device connection/disconnection event
type AudioDeviceEvent struct {
	Type       uint32
	Timestamp  uint64
	Which      uint32
	Recording  uint8
	Padding1   uint8
	Padding2   uint8
	Padding3   uint8
}

// SensorEvent represents sensor update event
type SensorEvent struct {
	Type      uint32
	Timestamp uint64
	Which     int32
	Data      [6]float32
	Timestamp_us uint64
}

// UserEvent represents user-defined event
type UserEvent struct {
	Type      uint32
	Timestamp uint64
	WindowID  uint32
	Code      int32
	Data1     unsafe.Pointer
	Data2     unsafe.Pointer
}

// Keysym represents a key symbol
type Keysym struct {
	Scancode uint32
	Keycode  uint32
	Mod      uint16
	Unused   uint16
}

// Button state constants
const (
	RELEASED = 0
	PRESSED  = 1
)

// Mouse button constants
const (
	BUTTON_LEFT   = 1
	BUTTON_MIDDLE = 2
	BUTTON_RIGHT  = 3
	BUTTON_X1     = 4
	BUTTON_X2     = 5
)

// Hat position constants
const (
	HAT_CENTERED  = 0x00
	HAT_UP        = 0x01
	HAT_RIGHT     = 0x02
	HAT_DOWN      = 0x04
	HAT_LEFT      = 0x08
	HAT_RIGHTUP   = HAT_RIGHT | HAT_UP
	HAT_RIGHTDOWN = HAT_RIGHT | HAT_DOWN
	HAT_LEFTUP    = HAT_LEFT | HAT_UP
	HAT_LEFTDOWN  = HAT_LEFT | HAT_DOWN
)

// Event filter function type
type EventFilter func(userdata unsafe.Pointer, event *Event) int32

// Event watch function type
type EventWatchFunc func(userdata unsafe.Pointer, event *Event) int32

var (
	// Core event function pointers
	sdl_PollEvent            func(event uintptr) bool
	sdl_WaitEvent            func(event uintptr) bool
	sdl_WaitEventTimeout     func(event uintptr, timeoutMS int32) bool
	sdl_PushEvent            func(event uintptr) int32
	
	// Event function pointers
	sdl_PumpEvents            func()
	sdl_PeepEvents            func(events uintptr, numevents int32, action int32, minType, maxType uint32) int32
	sdl_HasEvent              func(eventType uint32) bool
	sdl_HasEvents             func(minType, maxType uint32) bool
	sdl_FlushEvent            func(eventType uint32)
	sdl_FlushEvents           func(minType, maxType uint32)
	sdl_SetEventFilter        func(filter uintptr, userdata unsafe.Pointer)
	sdl_GetEventFilter        func(filter *uintptr, userdata *unsafe.Pointer) bool
	sdl_AddEventWatch         func(filter uintptr, userdata unsafe.Pointer) bool
	sdl_RemoveEventWatch      func(filter uintptr, userdata unsafe.Pointer)
	sdl_FilterEvents          func(filter uintptr, userdata unsafe.Pointer)
	sdl_SetEventEnabled       func(eventType uint32, enabled bool)
	sdl_EventEnabled          func(eventType uint32) bool
	sdl_RegisterEvents        func(numevents int32) uint32
	sdl_GetWindowFromEvent    func(event uintptr) uintptr
)

// Register event function pointers
func registerEventFunctions() error {
	// Core event functions
	if err := registerFunction(&sdl_PollEvent, "SDL_PollEvent"); err != nil {
		return err
	}
	
	// Skip extended event functions for now
	// (Extended functions commented out to avoid missing function errors)
	
	return nil
}

// Event functions

// PollEvent checks for currently pending events.
func PollEvent() *Event {
	return PollEventMinimal()
}

// WaitEvent waits indefinitely for the next available event.
func WaitEvent() (*Event, error) {
	clearError()
	event := &Event{}
	if sdl_WaitEvent(uintptr(unsafe.Pointer(event))) {
		return event, nil
	}
	return nil, getError()
}

// WaitEventTimeout waits until the specified timeout for the next available event.
func WaitEventTimeout(timeoutMS int32) *Event {
	event := &Event{}
	if sdl_WaitEventTimeout(uintptr(unsafe.Pointer(event)), timeoutMS) {
		return event
	}
	return nil
}

// PumpEvents pumps the event loop, gathering events from the input devices.
func PumpEvents() {
	sdl_PumpEvents()
}

// HasEvent checks to see if certain events are in the event queue.
func HasEvent(eventType uint32) bool {
	return sdl_HasEvent(eventType)
}

// HasEvents checks to see if events within a range are in the event queue.
func HasEvents(minType, maxType uint32) bool {
	return sdl_HasEvents(minType, maxType)
}

// FlushEvent clears events of a specific type from the event queue.
func FlushEvent(eventType uint32) {
	sdl_FlushEvent(eventType)
}

// FlushEvents clears events within a range of types from the event queue.
func FlushEvents(minType, maxType uint32) {
	sdl_FlushEvents(minType, maxType)
}

// PushEvent adds an event to the event queue.
func PushEvent(event *Event) error {
	clearError()
	if result := sdl_PushEvent(uintptr(unsafe.Pointer(event))); result < 0 {
		return getError()
	}
	return nil
}

// SetEventEnabled enables or disables processing of certain event types.
func SetEventEnabled(eventType uint32, enabled bool) {
	sdl_SetEventEnabled(eventType, enabled)
}

// IsEventEnabled checks if processing of a certain event type is enabled.
func IsEventEnabled(eventType uint32) bool {
	return sdl_EventEnabled(eventType)
}

// RegisterEvents allocates a set of user-defined events.
func RegisterEvents(numevents int32) uint32 {
	return sdl_RegisterEvents(numevents)
}

// GetWindowFromEvent gets the window associated with an event.
func GetWindowFromEvent(event *Event) *Window {
	ptr := sdl_GetWindowFromEvent(uintptr(unsafe.Pointer(event)))
	if ptr == 0 {
		return nil
	}
	return &Window{ptr: ptr}
}

// Event methods

// GetType returns the event type.
func (e *Event) GetType() uint32 {
	return e.Type
}

// GetTimestamp returns the event timestamp.
func (e *Event) GetTimestamp() uint64 {
	return e.Timestamp
}

// AsQuitEvent converts the event to a QuitEvent.
func (e *Event) AsQuitEvent() *QuitEvent {
	if e.Type != EVENT_QUIT {
		return nil
	}
	return (*QuitEvent)(unsafe.Pointer(e))
}

// AsWindowEvent converts the event to a WindowEvent.
func (e *Event) AsWindowEvent() *WindowEvent {
	if e.Type < EVENT_WINDOW_SHOWN || e.Type > EVENT_WINDOW_HDR_STATE_CHANGED {
		return nil
	}
	return (*WindowEvent)(unsafe.Pointer(e))
}

// AsKeyboardEvent converts the event to a KeyboardEvent.
func (e *Event) AsKeyboardEvent() *KeyboardEvent {
	if e.Type != EVENT_KEY_DOWN && e.Type != EVENT_KEY_UP {
		return nil
	}
	return (*KeyboardEvent)(unsafe.Pointer(e))
}

// AsTextEditingEvent converts the event to a TextEditingEvent.
func (e *Event) AsTextEditingEvent() *TextEditingEvent {
	if e.Type != EVENT_TEXT_EDITING {
		return nil
	}
	return (*TextEditingEvent)(unsafe.Pointer(e))
}

// AsTextInputEvent converts the event to a TextInputEvent.
func (e *Event) AsTextInputEvent() *TextInputEvent {
	if e.Type != EVENT_TEXT_INPUT {
		return nil
	}
	return (*TextInputEvent)(unsafe.Pointer(e))
}

// AsMouseMotionEvent converts the event to a MouseMotionEvent.
func (e *Event) AsMouseMotionEvent() *MouseMotionEvent {
	if e.Type != EVENT_MOUSE_MOTION {
		return nil
	}
	return (*MouseMotionEvent)(unsafe.Pointer(e))
}

// AsMouseButtonEvent converts the event to a MouseButtonEvent.
func (e *Event) AsMouseButtonEvent() *MouseButtonEvent {
	if e.Type != EVENT_MOUSE_BUTTON_DOWN && e.Type != EVENT_MOUSE_BUTTON_UP {
		return nil
	}
	return (*MouseButtonEvent)(unsafe.Pointer(e))
}

// AsMouseWheelEvent converts the event to a MouseWheelEvent.
func (e *Event) AsMouseWheelEvent() *MouseWheelEvent {
	if e.Type != EVENT_MOUSE_WHEEL {
		return nil
	}
	return (*MouseWheelEvent)(unsafe.Pointer(e))
}

// AsJoyAxisEvent converts the event to a JoyAxisEvent.
func (e *Event) AsJoyAxisEvent() *JoyAxisEvent {
	if e.Type != EVENT_JOYSTICK_AXIS_MOTION {
		return nil
	}
	return (*JoyAxisEvent)(unsafe.Pointer(e))
}

// AsJoyBallEvent converts the event to a JoyBallEvent.
func (e *Event) AsJoyBallEvent() *JoyBallEvent {
	if e.Type != EVENT_JOYSTICK_BALL_MOTION {
		return nil
	}
	return (*JoyBallEvent)(unsafe.Pointer(e))
}

// AsJoyHatEvent converts the event to a JoyHatEvent.
func (e *Event) AsJoyHatEvent() *JoyHatEvent {
	if e.Type != EVENT_JOYSTICK_HAT_MOTION {
		return nil
	}
	return (*JoyHatEvent)(unsafe.Pointer(e))
}

// AsJoyButtonEvent converts the event to a JoyButtonEvent.
func (e *Event) AsJoyButtonEvent() *JoyButtonEvent {
	if e.Type != EVENT_JOYSTICK_BUTTON_DOWN && e.Type != EVENT_JOYSTICK_BUTTON_UP {
		return nil
	}
	return (*JoyButtonEvent)(unsafe.Pointer(e))
}

// AsJoyDeviceEvent converts the event to a JoyDeviceEvent.
func (e *Event) AsJoyDeviceEvent() *JoyDeviceEvent {
	if e.Type != EVENT_JOYSTICK_ADDED && e.Type != EVENT_JOYSTICK_REMOVED {
		return nil
	}
	return (*JoyDeviceEvent)(unsafe.Pointer(e))
}

// AsGamepadAxisEvent converts the event to a GamepadAxisEvent.
func (e *Event) AsGamepadAxisEvent() *GamepadAxisEvent {
	if e.Type != EVENT_GAMEPAD_AXIS_MOTION {
		return nil
	}
	return (*GamepadAxisEvent)(unsafe.Pointer(e))
}

// AsGamepadButtonEvent converts the event to a GamepadButtonEvent.
func (e *Event) AsGamepadButtonEvent() *GamepadButtonEvent {
	if e.Type != EVENT_GAMEPAD_BUTTON_DOWN && e.Type != EVENT_GAMEPAD_BUTTON_UP {
		return nil
	}
	return (*GamepadButtonEvent)(unsafe.Pointer(e))
}

// AsGamepadDeviceEvent converts the event to a GamepadDeviceEvent.
func (e *Event) AsGamepadDeviceEvent() *GamepadDeviceEvent {
	if e.Type != EVENT_GAMEPAD_ADDED && e.Type != EVENT_GAMEPAD_REMOVED {
		return nil
	}
	return (*GamepadDeviceEvent)(unsafe.Pointer(e))
}

// AsTouchFingerEvent converts the event to a TouchFingerEvent.
func (e *Event) AsTouchFingerEvent() *TouchFingerEvent {
	if e.Type != EVENT_FINGER_DOWN && e.Type != EVENT_FINGER_UP && e.Type != EVENT_FINGER_MOTION {
		return nil
	}
	return (*TouchFingerEvent)(unsafe.Pointer(e))
}

// AsDropEvent converts the event to a DropEvent.
func (e *Event) AsDropEvent() *DropEvent {
	if e.Type < EVENT_DROP_FILE || e.Type > EVENT_DROP_POSITION {
		return nil
	}
	return (*DropEvent)(unsafe.Pointer(e))
}

// AsAudioDeviceEvent converts the event to an AudioDeviceEvent.
func (e *Event) AsAudioDeviceEvent() *AudioDeviceEvent {
	if e.Type < EVENT_AUDIO_DEVICE_ADDED || e.Type > EVENT_AUDIO_DEVICE_FORMAT_CHANGED {
		return nil
	}
	return (*AudioDeviceEvent)(unsafe.Pointer(e))
}

// AsSensorEvent converts the event to a SensorEvent.
func (e *Event) AsSensorEvent() *SensorEvent {
	if e.Type != EVENT_SENSOR_UPDATE {
		return nil
	}
	return (*SensorEvent)(unsafe.Pointer(e))
}

// AsUserEvent converts the event to a UserEvent.
func (e *Event) AsUserEvent() *UserEvent {
	if e.Type < EVENT_USER {
		return nil
	}
	return (*UserEvent)(unsafe.Pointer(e))
}

// Helper methods for DropEvent
func (d *DropEvent) GetSource() string {
	if d.Source == nil {
		return ""
	}
	return ptrToString(d.Source)
}

func (d *DropEvent) GetData() string {
	if d.Data == nil {
		return ""
	}
	return ptrToString(d.Data)
}

// Helper methods for TextEditingEvent
func (t *TextEditingEvent) GetText() string {
	return string(t.Text[:])
}

// Helper methods for TextInputEvent
func (t *TextInputEvent) GetText() string {
	return string(t.Text[:])
}