// SDL3 constants and type definitions for Go bindings
// This file provides comprehensive constants and types needed for game development
// with SDL3, including scancodes, window flags, blend modes, and event constants.
package sdl

// Scancode represents a physical key position on the keyboard
// Based on the USB keyboard usage page standard
type Scancode uint32

// WindowFlags represents window creation and state flags
type WindowFlags uint64

// BlendMode represents different blending modes for rendering operations
type BlendMode uint32

// Keymod represents key modifier flags
type Keymod uint16

// =====================================================
// SCANCODE CONSTANTS (Physical keyboard key positions)
// =====================================================

const (
	// Unknown scancode
	SCANCODE_UNKNOWN Scancode = 0

	// Letters (A-Z) - based on USB HID usage page
	SCANCODE_A Scancode = 4
	SCANCODE_B Scancode = 5
	SCANCODE_C Scancode = 6
	SCANCODE_D Scancode = 7
	SCANCODE_E Scancode = 8
	SCANCODE_F Scancode = 9
	SCANCODE_G Scancode = 10
	SCANCODE_H Scancode = 11
	SCANCODE_I Scancode = 12
	SCANCODE_J Scancode = 13
	SCANCODE_K Scancode = 14
	SCANCODE_L Scancode = 15
	SCANCODE_M Scancode = 16
	SCANCODE_N Scancode = 17
	SCANCODE_O Scancode = 18
	SCANCODE_P Scancode = 19
	SCANCODE_Q Scancode = 20
	SCANCODE_R Scancode = 21
	SCANCODE_S Scancode = 22
	SCANCODE_T Scancode = 23
	SCANCODE_U Scancode = 24
	SCANCODE_V Scancode = 25
	SCANCODE_W Scancode = 26
	SCANCODE_X Scancode = 27
	SCANCODE_Y Scancode = 28
	SCANCODE_Z Scancode = 29

	// Numbers (1-0)
	SCANCODE_1 Scancode = 30
	SCANCODE_2 Scancode = 31
	SCANCODE_3 Scancode = 32
	SCANCODE_4 Scancode = 33
	SCANCODE_5 Scancode = 34
	SCANCODE_6 Scancode = 35
	SCANCODE_7 Scancode = 36
	SCANCODE_8 Scancode = 37
	SCANCODE_9 Scancode = 38
	SCANCODE_0 Scancode = 39

	// Common keys
	SCANCODE_RETURN    Scancode = 40
	SCANCODE_ESCAPE    Scancode = 41
	SCANCODE_BACKSPACE Scancode = 42
	SCANCODE_TAB       Scancode = 43
	SCANCODE_SPACE     Scancode = 44

	// Punctuation
	SCANCODE_MINUS        Scancode = 45
	SCANCODE_EQUALS       Scancode = 46
	SCANCODE_LEFTBRACKET  Scancode = 47
	SCANCODE_RIGHTBRACKET Scancode = 48
	SCANCODE_BACKSLASH    Scancode = 49
	SCANCODE_NONUSHASH    Scancode = 50 // ISO USB keyboards have \| key
	SCANCODE_SEMICOLON    Scancode = 51
	SCANCODE_APOSTROPHE   Scancode = 52
	SCANCODE_GRAVE        Scancode = 53 // Located in the top left corner (grave accent and tilde)
	SCANCODE_COMMA        Scancode = 54
	SCANCODE_PERIOD       Scancode = 55
	SCANCODE_SLASH        Scancode = 56

	// Lock keys
	SCANCODE_CAPSLOCK Scancode = 57

	// Function keys (F1-F24)
	SCANCODE_F1  Scancode = 58
	SCANCODE_F2  Scancode = 59
	SCANCODE_F3  Scancode = 60
	SCANCODE_F4  Scancode = 61
	SCANCODE_F5  Scancode = 62
	SCANCODE_F6  Scancode = 63
	SCANCODE_F7  Scancode = 64
	SCANCODE_F8  Scancode = 65
	SCANCODE_F9  Scancode = 66
	SCANCODE_F10 Scancode = 67
	SCANCODE_F11 Scancode = 68
	SCANCODE_F12 Scancode = 69

	// Screen control keys
	SCANCODE_PRINTSCREEN Scancode = 70
	SCANCODE_SCROLLLOCK  Scancode = 71
	SCANCODE_PAUSE       Scancode = 72

	// Navigation cluster
	SCANCODE_INSERT   Scancode = 73
	SCANCODE_HOME     Scancode = 74
	SCANCODE_PAGEUP   Scancode = 75
	SCANCODE_DELETE   Scancode = 76
	SCANCODE_END      Scancode = 77
	SCANCODE_PAGEDOWN Scancode = 78

	// Arrow keys (critical for games)
	SCANCODE_RIGHT Scancode = 79
	SCANCODE_LEFT  Scancode = 80
	SCANCODE_DOWN  Scancode = 81
	SCANCODE_UP    Scancode = 82

	// Keypad
	SCANCODE_NUMLOCKCLEAR Scancode = 83 // NumLock on PC, Clear on Mac
	SCANCODE_KP_DIVIDE    Scancode = 84
	SCANCODE_KP_MULTIPLY  Scancode = 85
	SCANCODE_KP_MINUS     Scancode = 86
	SCANCODE_KP_PLUS      Scancode = 87
	SCANCODE_KP_ENTER     Scancode = 88
	SCANCODE_KP_1         Scancode = 89
	SCANCODE_KP_2         Scancode = 90
	SCANCODE_KP_3         Scancode = 91
	SCANCODE_KP_4         Scancode = 92
	SCANCODE_KP_5         Scancode = 93
	SCANCODE_KP_6         Scancode = 94
	SCANCODE_KP_7         Scancode = 95
	SCANCODE_KP_8         Scancode = 96
	SCANCODE_KP_9         Scancode = 97
	SCANCODE_KP_0         Scancode = 98
	SCANCODE_KP_PERIOD    Scancode = 99

	// International keys
	SCANCODE_NONUSBACKSLASH Scancode = 100 // This is the additional key that ISO keyboards have over ANSI
	SCANCODE_APPLICATION    Scancode = 101 // Windows contextual menu, compose
	SCANCODE_POWER          Scancode = 102 // The USB document says this is a status flag, not a physical key

	// Keypad equals
	SCANCODE_KP_EQUALS Scancode = 103

	// Extended function keys
	SCANCODE_F13 Scancode = 104
	SCANCODE_F14 Scancode = 105
	SCANCODE_F15 Scancode = 106
	SCANCODE_F16 Scancode = 107
	SCANCODE_F17 Scancode = 108
	SCANCODE_F18 Scancode = 109
	SCANCODE_F19 Scancode = 110
	SCANCODE_F20 Scancode = 111
	SCANCODE_F21 Scancode = 112
	SCANCODE_F22 Scancode = 113
	SCANCODE_F23 Scancode = 114
	SCANCODE_F24 Scancode = 115

	// Additional keys
	SCANCODE_EXECUTE     Scancode = 116
	SCANCODE_HELP        Scancode = 117
	SCANCODE_MENU        Scancode = 118
	SCANCODE_SELECT      Scancode = 119
	SCANCODE_STOP        Scancode = 120
	SCANCODE_AGAIN       Scancode = 121 // Redo
	SCANCODE_UNDO        Scancode = 122
	SCANCODE_CUT         Scancode = 123
	SCANCODE_COPY        Scancode = 124
	SCANCODE_PASTE       Scancode = 125
	SCANCODE_FIND        Scancode = 126
	SCANCODE_MUTE        Scancode = 127
	SCANCODE_VOLUMEUP    Scancode = 128
	SCANCODE_VOLUMEDOWN  Scancode = 129
	SCANCODE_KP_COMMA    Scancode = 133
	SCANCODE_KP_EQUALSAS400 Scancode = 134

	// International keys 2
	SCANCODE_INTERNATIONAL1 Scancode = 135
	SCANCODE_INTERNATIONAL2 Scancode = 136
	SCANCODE_INTERNATIONAL3 Scancode = 137 // Yen
	SCANCODE_INTERNATIONAL4 Scancode = 138
	SCANCODE_INTERNATIONAL5 Scancode = 139
	SCANCODE_INTERNATIONAL6 Scancode = 140
	SCANCODE_INTERNATIONAL7 Scancode = 141
	SCANCODE_INTERNATIONAL8 Scancode = 142
	SCANCODE_INTERNATIONAL9 Scancode = 143

	// Language keys
	SCANCODE_LANG1 Scancode = 144 // Hangul/English toggle
	SCANCODE_LANG2 Scancode = 145 // Hanja conversion
	SCANCODE_LANG3 Scancode = 146 // Katakana
	SCANCODE_LANG4 Scancode = 147 // Hiragana
	SCANCODE_LANG5 Scancode = 148 // Zenkaku/Hankaku
	SCANCODE_LANG6 Scancode = 149
	SCANCODE_LANG7 Scancode = 150
	SCANCODE_LANG8 Scancode = 151
	SCANCODE_LANG9 Scancode = 152

	// Modifier keys - Left side
	SCANCODE_LCTRL  Scancode = 224
	SCANCODE_LSHIFT Scancode = 225
	SCANCODE_LALT   Scancode = 226
	SCANCODE_LGUI   Scancode = 227 // Windows/Cmd key

	// Modifier keys - Right side
	SCANCODE_RCTRL  Scancode = 228
	SCANCODE_RSHIFT Scancode = 229
	SCANCODE_RALT   Scancode = 230 // Alt Gr key
	SCANCODE_RGUI   Scancode = 231 // Windows/Cmd key

	// Mobile phone keys
	SCANCODE_MODE      Scancode = 257 // ModeSwitch key
	SCANCODE_SLEEP     Scancode = 258
	SCANCODE_WAKE      Scancode = 259
	SCANCODE_CHANNEL_INCREMENT Scancode = 260
	SCANCODE_CHANNEL_DECREMENT Scancode = 261

	// Media keys
	SCANCODE_MEDIA_PLAY        Scancode = 262
	SCANCODE_MEDIA_PAUSE       Scancode = 263
	SCANCODE_MEDIA_RECORD      Scancode = 264
	SCANCODE_MEDIA_FAST_FORWARD Scancode = 265
	SCANCODE_MEDIA_REWIND      Scancode = 266
	SCANCODE_MEDIA_NEXT_TRACK  Scancode = 267
	SCANCODE_MEDIA_PREVIOUS_TRACK Scancode = 268
	SCANCODE_MEDIA_STOP        Scancode = 269
	SCANCODE_MEDIA_EJECT       Scancode = 270

	// Phone keys
	SCANCODE_SOFTLEFT  Scancode = 287 // Usually situated below the display on phones
	SCANCODE_SOFTRIGHT Scancode = 288
	SCANCODE_CALL      Scancode = 289 // The "Answer" key
	SCANCODE_ENDCALL   Scancode = 290 // The "Hang up" key

	// Reserved range for dynamic keycodes
	SCANCODE_RESERVED Scancode = 400

	// Scancode count (for array bounds)
	SCANCODE_COUNT Scancode = 512
)

// Note: WINDOW_ flags are already defined in sdl.go - WindowFlags type provided here for type safety

// Note: Basic BLENDMODE_ constants already defined in renderer.go - BlendMode type provided here for type safety
// Additional blend modes for advanced rendering
const (
	// Pre-multiplied alpha blending: dstRGBA = srcRGBA + (dstRGBA * (1-srcA))
	BLENDMODE_BLEND_PREMULTIPLIED BlendMode = 0x00000010

	// Pre-multiplied additive blending: dstRGB = srcRGB + dstRGB, dstA = dstA
	BLENDMODE_ADD_PREMULTIPLIED BlendMode = 0x00000020
)

// =====================================================
// KEY MODIFIER CONSTANTS
// =====================================================

const (
	KMOD_NONE     Keymod = 0x0000
	KMOD_LSHIFT   Keymod = 0x0001
	KMOD_RSHIFT   Keymod = 0x0002
	KMOD_LCTRL    Keymod = 0x0040
	KMOD_RCTRL    Keymod = 0x0080
	KMOD_LALT     Keymod = 0x0100
	KMOD_RALT     Keymod = 0x0200
	KMOD_LGUI     Keymod = 0x0400
	KMOD_RGUI     Keymod = 0x0800
	KMOD_NUM      Keymod = 0x1000
	KMOD_CAPS     Keymod = 0x2000
	KMOD_MODE     Keymod = 0x4000
	KMOD_SCROLL   Keymod = 0x8000

	// Convenience constants
	KMOD_CTRL  = KMOD_LCTRL | KMOD_RCTRL
	KMOD_SHIFT = KMOD_LSHIFT | KMOD_RSHIFT
	KMOD_ALT   = KMOD_LALT | KMOD_RALT
	KMOD_GUI   = KMOD_LGUI | KMOD_RGUI
)

// =====================================================
// ADDITIONAL GAME-SPECIFIC CONSTANTS
// =====================================================

// Renderer flags
const (
	RENDERER_SOFTWARE      = 0x00000001
	RENDERER_ACCELERATED   = 0x00000002
	RENDERER_PRESENTVSYNC  = 0x00000004
	RENDERER_TARGETTEXTURE = 0x00000008
)

// Texture access patterns
const (
	TEXTUREACCESS_STATIC    = 0 // Changes rarely, not lockable
	TEXTUREACCESS_STREAMING = 1 // Changes frequently, lockable
	TEXTUREACCESS_TARGET    = 2 // Can be used as a render target
)

// Pixel format constants (commonly used in games)
const (
	PIXELFORMAT_UNKNOWN     = 0
	PIXELFORMAT_INDEX1LSB   = 0x11100100
	PIXELFORMAT_INDEX1MSB   = 0x11200100
	PIXELFORMAT_INDEX4LSB   = 0x12100400
	PIXELFORMAT_INDEX4MSB   = 0x12200400
	PIXELFORMAT_INDEX8      = 0x13000801
	PIXELFORMAT_RGB332      = 0x14110801
	PIXELFORMAT_RGB444      = 0x15120C02
	PIXELFORMAT_RGB555      = 0x15130F02
	PIXELFORMAT_BGR555      = 0x15530F02
	PIXELFORMAT_ARGB4444    = 0x15321002
	PIXELFORMAT_RGBA4444    = 0x15421002
	PIXELFORMAT_ABGR4444    = 0x15721002
	PIXELFORMAT_BGRA4444    = 0x15821002
	PIXELFORMAT_ARGB1555    = 0x15331002
	PIXELFORMAT_RGBA5551    = 0x15441002
	PIXELFORMAT_ABGR1555    = 0x15731002
	PIXELFORMAT_BGRA5551    = 0x15841002
	PIXELFORMAT_RGB565      = 0x15151002
	PIXELFORMAT_BGR565      = 0x15551002
	PIXELFORMAT_RGB24       = 0x17101803
	PIXELFORMAT_BGR24       = 0x17401803
	PIXELFORMAT_RGB888      = 0x16161804
	PIXELFORMAT_RGBX8888    = 0x16261804
	PIXELFORMAT_BGR888      = 0x16561804
	PIXELFORMAT_BGRX8888    = 0x16661804
	PIXELFORMAT_ARGB8888    = 0x16362004
	PIXELFORMAT_RGBA8888    = 0x16462004
	PIXELFORMAT_ABGR8888    = 0x16762004
	PIXELFORMAT_BGRA8888    = 0x16862004
	PIXELFORMAT_ARGB2101010 = 0x16372004
	PIXELFORMAT_RGBA32      = PIXELFORMAT_ABGR8888
	PIXELFORMAT_ARGB32      = PIXELFORMAT_BGRA8888
	PIXELFORMAT_BGRA32      = PIXELFORMAT_ARGB8888
	PIXELFORMAT_ABGR32      = PIXELFORMAT_RGBA8888
)

// Audio format mask constants (for games with sound - specific formats defined in audio.go)
const (
	AUDIO_MASK_BITSIZE    = 0xFF
	AUDIO_MASK_FLOAT      = 1 << 8
	AUDIO_MASK_BIG_ENDIAN = 1 << 12
	AUDIO_MASK_SIGNED     = 1 << 15
)

// Game controller constants
const (
	GAMEPAD_AXIS_INVALID      = -1
	GAMEPAD_AXIS_LEFTX        = 0
	GAMEPAD_AXIS_LEFTY        = 1
	GAMEPAD_AXIS_RIGHTX       = 2
	GAMEPAD_AXIS_RIGHTY       = 3
	GAMEPAD_AXIS_LEFT_TRIGGER = 4
	GAMEPAD_AXIS_RIGHT_TRIGGER = 5
	GAMEPAD_AXIS_MAX          = 6

	GAMEPAD_BUTTON_INVALID       = -1
	GAMEPAD_BUTTON_A             = 0
	GAMEPAD_BUTTON_B             = 1
	GAMEPAD_BUTTON_X             = 2
	GAMEPAD_BUTTON_Y             = 3
	GAMEPAD_BUTTON_BACK          = 4
	GAMEPAD_BUTTON_GUIDE         = 5
	GAMEPAD_BUTTON_START         = 6
	GAMEPAD_BUTTON_LEFT_STICK    = 7
	GAMEPAD_BUTTON_RIGHT_STICK   = 8
	GAMEPAD_BUTTON_LEFT_SHOULDER = 9
	GAMEPAD_BUTTON_RIGHT_SHOULDER = 10
	GAMEPAD_BUTTON_DPAD_UP       = 11
	GAMEPAD_BUTTON_DPAD_DOWN     = 12
	GAMEPAD_BUTTON_DPAD_LEFT     = 13
	GAMEPAD_BUTTON_DPAD_RIGHT    = 14
	GAMEPAD_BUTTON_MISC1         = 15
	GAMEPAD_BUTTON_PADDLE1       = 16
	GAMEPAD_BUTTON_PADDLE2       = 17
	GAMEPAD_BUTTON_PADDLE3       = 18
	GAMEPAD_BUTTON_PADDLE4       = 19
	GAMEPAD_BUTTON_TOUCHPAD      = 20
	GAMEPAD_BUTTON_MAX           = 21
)

// =====================================================
// TYPE HELPER METHODS
// =====================================================

// IsPrintable returns true if the scancode represents a printable character
func (s Scancode) IsPrintable() bool {
	return (s >= SCANCODE_A && s <= SCANCODE_Z) ||
		   (s >= SCANCODE_1 && s <= SCANCODE_0) ||
		   s == SCANCODE_SPACE ||
		   (s >= SCANCODE_MINUS && s <= SCANCODE_SLASH)
}

// IsModifier returns true if the scancode represents a modifier key
func (s Scancode) IsModifier() bool {
	return (s >= SCANCODE_LCTRL && s <= SCANCODE_RGUI)
}

// IsArrowKey returns true if the scancode represents an arrow key
func (s Scancode) IsArrowKey() bool {
	return s >= SCANCODE_RIGHT && s <= SCANCODE_UP
}

// IsFunctionKey returns true if the scancode represents a function key
func (s Scancode) IsFunctionKey() bool {
	return (s >= SCANCODE_F1 && s <= SCANCODE_F24)
}

// String returns the name of the scancode for debugging
func (s Scancode) String() string {
	switch s {
	case SCANCODE_A: return "A"
	case SCANCODE_B: return "B"
	case SCANCODE_C: return "C"
	case SCANCODE_D: return "D"
	case SCANCODE_E: return "E"
	case SCANCODE_F: return "F"
	case SCANCODE_G: return "G"
	case SCANCODE_H: return "H"
	case SCANCODE_I: return "I"
	case SCANCODE_J: return "J"
	case SCANCODE_K: return "K"
	case SCANCODE_L: return "L"
	case SCANCODE_M: return "M"
	case SCANCODE_N: return "N"
	case SCANCODE_O: return "O"
	case SCANCODE_P: return "P"
	case SCANCODE_Q: return "Q"
	case SCANCODE_R: return "R"
	case SCANCODE_S: return "S"
	case SCANCODE_T: return "T"
	case SCANCODE_U: return "U"
	case SCANCODE_V: return "V"
	case SCANCODE_W: return "W"
	case SCANCODE_X: return "X"
	case SCANCODE_Y: return "Y"
	case SCANCODE_Z: return "Z"
	case SCANCODE_UP: return "UP"
	case SCANCODE_DOWN: return "DOWN"
	case SCANCODE_LEFT: return "LEFT"
	case SCANCODE_RIGHT: return "RIGHT"
	case SCANCODE_SPACE: return "SPACE"
	case SCANCODE_ESCAPE: return "ESCAPE"
	case SCANCODE_RETURN: return "RETURN"
	case SCANCODE_LSHIFT: return "LSHIFT"
	case SCANCODE_RSHIFT: return "RSHIFT"
	case SCANCODE_LCTRL: return "LCTRL"
	case SCANCODE_RCTRL: return "RCTRL"
	case SCANCODE_LALT: return "LALT"
	case SCANCODE_RALT: return "RALT"
	default: return "UNKNOWN"
	}
}

// HasFlag checks if a window has a specific flag set
func (f WindowFlags) HasFlag(flag WindowFlags) bool {
	return (f & flag) == flag
}

// String returns a human-readable description of blend mode
func (b BlendMode) String() string {
	switch b {
	case BLENDMODE_NONE: return "NONE"
	case BLENDMODE_BLEND: return "BLEND" 
	case BLENDMODE_ADD: return "ADD"
	case BLENDMODE_MOD: return "MOD"
	case BLENDMODE_MUL: return "MUL"
	case BLENDMODE_BLEND_PREMULTIPLIED: return "BLEND_PREMULTIPLIED"
	case BLENDMODE_ADD_PREMULTIPLIED: return "ADD_PREMULTIPLIED"
	default: return "CUSTOM"
	}
}

// HasMod checks if a keymod has a specific modifier set
func (k Keymod) HasMod(mod Keymod) bool {
	return (k & mod) == mod
}