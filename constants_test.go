// Test file for SDL3 constants
package sdl

import (
	"testing"
)

func TestScancodeConstants(t *testing.T) {
	// Test arrow key constants
	if SCANCODE_UP != 82 {
		t.Errorf("SCANCODE_UP should be 82, got %d", SCANCODE_UP)
	}
	if SCANCODE_DOWN != 81 {
		t.Errorf("SCANCODE_DOWN should be 81, got %d", SCANCODE_DOWN)
	}
	if SCANCODE_LEFT != 80 {
		t.Errorf("SCANCODE_LEFT should be 80, got %d", SCANCODE_LEFT)
	}
	if SCANCODE_RIGHT != 79 {
		t.Errorf("SCANCODE_RIGHT should be 79, got %d", SCANCODE_RIGHT)
	}

	// Test letter constants
	if SCANCODE_A != 4 {
		t.Errorf("SCANCODE_A should be 4, got %d", SCANCODE_A)
	}
	if SCANCODE_Z != 29 {
		t.Errorf("SCANCODE_Z should be 29, got %d", SCANCODE_Z)
	}

	// Test function key constants
	if SCANCODE_F1 != 58 {
		t.Errorf("SCANCODE_F1 should be 58, got %d", SCANCODE_F1)
	}
	if SCANCODE_F12 != 69 {
		t.Errorf("SCANCODE_F12 should be 69, got %d", SCANCODE_F12)
	}
}

func TestScancodeHelperMethods(t *testing.T) {
	// Test IsArrowKey method
	if !SCANCODE_UP.IsArrowKey() {
		t.Error("SCANCODE_UP should be identified as arrow key")
	}
	if !SCANCODE_DOWN.IsArrowKey() {
		t.Error("SCANCODE_DOWN should be identified as arrow key")
	}
	if !SCANCODE_LEFT.IsArrowKey() {
		t.Error("SCANCODE_LEFT should be identified as arrow key")
	}
	if !SCANCODE_RIGHT.IsArrowKey() {
		t.Error("SCANCODE_RIGHT should be identified as arrow key")
	}
	if SCANCODE_A.IsArrowKey() {
		t.Error("SCANCODE_A should not be identified as arrow key")
	}

	// Test IsPrintable method
	if !SCANCODE_A.IsPrintable() {
		t.Error("SCANCODE_A should be identified as printable")
	}
	if !SCANCODE_SPACE.IsPrintable() {
		t.Error("SCANCODE_SPACE should be identified as printable")
	}
	if SCANCODE_UP.IsPrintable() {
		t.Error("SCANCODE_UP should not be identified as printable")
	}

	// Test IsModifier method
	if !SCANCODE_LSHIFT.IsModifier() {
		t.Error("SCANCODE_LSHIFT should be identified as modifier")
	}
	if !SCANCODE_LCTRL.IsModifier() {
		t.Error("SCANCODE_LCTRL should be identified as modifier")
	}
	if SCANCODE_A.IsModifier() {
		t.Error("SCANCODE_A should not be identified as modifier")
	}

	// Test IsFunctionKey method
	if !SCANCODE_F1.IsFunctionKey() {
		t.Error("SCANCODE_F1 should be identified as function key")
	}
	if !SCANCODE_F12.IsFunctionKey() {
		t.Error("SCANCODE_F12 should be identified as function key")
	}
	if SCANCODE_A.IsFunctionKey() {
		t.Error("SCANCODE_A should not be identified as function key")
	}
}

func TestScancodeStringMethod(t *testing.T) {
	// Test String method for common keys
	if SCANCODE_UP.String() != "UP" {
		t.Errorf("SCANCODE_UP.String() should be 'UP', got '%s'", SCANCODE_UP.String())
	}
	if SCANCODE_DOWN.String() != "DOWN" {
		t.Errorf("SCANCODE_DOWN.String() should be 'DOWN', got '%s'", SCANCODE_DOWN.String())
	}
	if SCANCODE_A.String() != "A" {
		t.Errorf("SCANCODE_A.String() should be 'A', got '%s'", SCANCODE_A.String())
	}
	if SCANCODE_SPACE.String() != "SPACE" {
		t.Errorf("SCANCODE_SPACE.String() should be 'SPACE', got '%s'", SCANCODE_SPACE.String())
	}
}

func TestWindowFlagsType(t *testing.T) {
	// Test WindowFlags type exists and works with existing constants
	var flags WindowFlags = WINDOW_SHOWN | WINDOW_RESIZABLE
	
	if !flags.HasFlag(WINDOW_SHOWN) {
		t.Error("WindowFlags should have WINDOW_SHOWN flag")
	}
	if !flags.HasFlag(WINDOW_RESIZABLE) {
		t.Error("WindowFlags should have WINDOW_RESIZABLE flag")
	}
	if flags.HasFlag(WINDOW_FULLSCREEN) {
		t.Error("WindowFlags should not have WINDOW_FULLSCREEN flag")
	}
}

func TestBlendModeType(t *testing.T) {
	// Test BlendMode type with existing constants
	mode := BlendMode(BLENDMODE_BLEND)
	if mode.String() != "BLEND" {
		t.Errorf("BLENDMODE_BLEND.String() should be 'BLEND', got '%s'", mode.String())
	}

	// Test advanced blend modes
	advancedMode := BLENDMODE_BLEND_PREMULTIPLIED
	if advancedMode.String() != "BLEND_PREMULTIPLIED" {
		t.Errorf("BLENDMODE_BLEND_PREMULTIPLIED.String() should be 'BLEND_PREMULTIPLIED', got '%s'", advancedMode.String())
	}
}

func TestKeymodType(t *testing.T) {
	// Test Keymod type and methods
	mod := KMOD_CTRL | KMOD_SHIFT
	
	if !mod.HasMod(KMOD_CTRL) {
		t.Error("Keymod should have KMOD_CTRL")
	}
	if !mod.HasMod(KMOD_SHIFT) {
		t.Error("Keymod should have KMOD_SHIFT")
	}
	if mod.HasMod(KMOD_ALT) {
		t.Error("Keymod should not have KMOD_ALT")
	}
}

func TestGamepadConstants(t *testing.T) {
	// Test gamepad button constants
	if GAMEPAD_BUTTON_A != 0 {
		t.Errorf("GAMEPAD_BUTTON_A should be 0, got %d", GAMEPAD_BUTTON_A)
	}
	if GAMEPAD_BUTTON_DPAD_UP != 11 {
		t.Errorf("GAMEPAD_BUTTON_DPAD_UP should be 11, got %d", GAMEPAD_BUTTON_DPAD_UP)
	}
	if GAMEPAD_AXIS_LEFTX != 0 {
		t.Errorf("GAMEPAD_AXIS_LEFTX should be 0, got %d", GAMEPAD_AXIS_LEFTX)
	}
}

func TestPixelFormatConstants(t *testing.T) {
	// Test pixel format constants
	if PIXELFORMAT_RGB888 != 0x16161804 {
		t.Errorf("PIXELFORMAT_RGB888 should be 0x16161804, got 0x%x", PIXELFORMAT_RGB888)
	}
	if PIXELFORMAT_RGBA8888 != 0x16462004 {
		t.Errorf("PIXELFORMAT_RGBA8888 should be 0x16462004, got 0x%x", PIXELFORMAT_RGBA8888)
	}
}