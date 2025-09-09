// Audio example for SDL3 Go bindings
// Demonstrates basic audio device enumeration and setup
package main

import (
	"fmt"
	"log"
	"time"

	sdl "github.com/christerso/SDL3-go"
)

func main() {
	fmt.Println("SDL3 Audio Test")
	fmt.Println("===============")

	// Initialize SDL with audio subsystem
	if err := sdl.Init(sdl.INIT_AUDIO); err != nil {
		log.Fatal("Failed to initialize SDL:", err)
	}
	defer sdl.Quit()

	// List audio drivers
	fmt.Printf("Available audio drivers (%d):\n", sdl.GetNumAudioDrivers())
	for i := int32(0); i < sdl.GetNumAudioDrivers(); i++ {
		fmt.Printf("  %d: %s\n", i, sdl.GetAudioDriver(i))
	}

	// Show current driver
	fmt.Printf("\nCurrent audio driver: %s\n", sdl.GetCurrentAudioDriver())

	// List playback devices
	fmt.Println("\nPlayback devices:")
	playbackDevices, err := sdl.GetAudioPlaybackDevices()
	if err != nil {
		log.Printf("Failed to get playback devices: %v\n", err)
	} else {
		for i, device := range playbackDevices {
			name := device.GetName()
			spec, sampleFrames, err := device.GetFormat()
			if err != nil {
				fmt.Printf("  %d: %s (format unknown)\n", i, name)
			} else {
				fmt.Printf("  %d: %s (%d Hz, %d channels, format 0x%x, %d frames)\n",
					i, name, spec.Freq, spec.Channels, spec.Format, sampleFrames)
			}
		}
	}

	// List recording devices
	fmt.Println("\nRecording devices:")
	recordingDevices, err := sdl.GetAudioRecordingDevices()
	if err != nil {
		log.Printf("Failed to get recording devices: %v\n", err)
	} else {
		for i, device := range recordingDevices {
			name := device.GetName()
			spec, sampleFrames, err := device.GetFormat()
			if err != nil {
				fmt.Printf("  %d: %s (format unknown)\n", i, name)
			} else {
				fmt.Printf("  %d: %s (%d Hz, %d channels, format 0x%x, %d frames)\n",
					i, name, spec.Freq, spec.Channels, spec.Format, sampleFrames)
			}
		}
	}

	// Try to open default playback device
	if len(playbackDevices) > 0 {
		fmt.Println("\nTrying to open default playback device...")
		
		// Create audio spec
		spec := &sdl.AudioSpec{
			Format:   sdl.AUDIO_F32, // 32-bit float
			Channels: 2,             // Stereo
			Freq:     44100,         // 44.1 kHz
		}

		deviceID, err := playbackDevices[0].Open(spec)
		if err != nil {
			log.Printf("Failed to open audio device: %v\n", err)
		} else {
			fmt.Printf("Successfully opened audio device (ID: %d)\n", deviceID)
			
			// Try to get device gain
			gain := sdl.GetAudioDeviceGain(deviceID)
			fmt.Printf("Device gain: %.2f\n", gain)
			
			// Test pause/resume
			fmt.Println("Testing pause/resume...")
			if err := sdl.PauseAudioDevice(deviceID); err != nil {
				log.Printf("Failed to pause device: %v\n", err)
			} else {
				fmt.Println("Device paused")
				time.Sleep(1 * time.Second)
				
				if err := sdl.ResumeAudioDevice(deviceID); err != nil {
					log.Printf("Failed to resume device: %v\n", err)
				} else {
					fmt.Println("Device resumed")
				}
			}
			
			// Close the device
			sdl.CloseAudioDevice(deviceID)
			fmt.Println("Audio device closed")
		}
	}

	// Create an audio stream
	fmt.Println("\nTesting audio stream...")
	srcSpec := &sdl.AudioSpec{
		Format:   sdl.AUDIO_S16,
		Channels: 1, // Mono
		Freq:     22050,
	}
	dstSpec := &sdl.AudioSpec{
		Format:   sdl.AUDIO_F32,
		Channels: 2, // Stereo
		Freq:     44100,
	}

	stream, err := sdl.CreateAudioStream(srcSpec, dstSpec)
	if err != nil {
		log.Printf("Failed to create audio stream: %v\n", err)
	} else {
		fmt.Println("Audio stream created successfully")
		
		// Test stream properties
		ratio := stream.GetFrequencyRatio()
		gain := stream.GetGain()
		fmt.Printf("Stream frequency ratio: %.2f, gain: %.2f\n", ratio, gain)
		
		// Clean up
		stream.Destroy()
		fmt.Println("Audio stream destroyed")
	}

	fmt.Println("\nAudio test completed!")
}