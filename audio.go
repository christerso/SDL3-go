// Audio subsystem for SDL3 Go bindings
package sdl

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

// AudioDevice represents an SDL audio device
type AudioDevice struct {
	ID uint32
}

// AudioSpec represents audio format specification
type AudioSpec struct {
	Format   uint32
	Channels int32
	Freq     int32
}

// AudioStream represents an audio stream
type AudioStream struct {
	ptr uintptr
}

// Audio format constants
const (
	AUDIO_U8       = 0x0008  // Unsigned 8-bit samples
	AUDIO_S8       = 0x8008  // Signed 8-bit samples
	AUDIO_U16LSB   = 0x0010  // Unsigned 16-bit samples (little endian)
	AUDIO_S16LSB   = 0x8010  // Signed 16-bit samples (little endian)
	AUDIO_U16MSB   = 0x1010  // Unsigned 16-bit samples (big endian)
	AUDIO_S16MSB   = 0x9010  // Signed 16-bit samples (big endian)
	AUDIO_U16      = AUDIO_U16LSB
	AUDIO_S16      = AUDIO_S16LSB
	AUDIO_S32LSB   = 0x8020  // 32-bit integer samples (little endian)
	AUDIO_S32MSB   = 0x9020  // 32-bit integer samples (big endian)
	AUDIO_S32      = AUDIO_S32LSB
	AUDIO_F32LSB   = 0x8120  // 32-bit floating point samples (little endian)
	AUDIO_F32MSB   = 0x9120  // 32-bit floating point samples (big endian)
	AUDIO_F32      = AUDIO_F32LSB
)

// Audio callback function type
type AudioCallback func(userdata unsafe.Pointer, stream *uint8, length int32)

var (
	// Audio function pointers
	sdl_GetNumAudioDrivers           func() int32
	sdl_GetAudioDriver               func(index int32) *byte
	sdl_GetCurrentAudioDriver        func() *byte
	sdl_GetAudioPlaybackDevices      func(count *int32) uintptr
	sdl_GetAudioRecordingDevices     func(count *int32) uintptr
	sdl_GetAudioDeviceName           func(devid uint32) *byte
	sdl_GetAudioDeviceFormat         func(devid uint32, spec *AudioSpec, sample_frames *int32) int32
	sdl_GetAudioDeviceChannelMap     func(devid uint32, count *int32) uintptr
	sdl_OpenAudioDevice              func(devid uint32, spec *AudioSpec) uint32
	sdl_OpenAudioDeviceStream        func(devid uint32, spec *AudioSpec, callback uintptr, userdata unsafe.Pointer) uintptr
	sdl_SetAudioPostmixCallback      func(devid uint32, callback uintptr, userdata unsafe.Pointer) int32
	sdl_LoadWAV                      func(path *byte, spec *AudioSpec, audio_buf **uint8, audio_len *uint32) int32
	sdl_LoadWAV_IO                   func(src uintptr, closeio bool, spec *AudioSpec, audio_buf **uint8, audio_len *uint32) int32
	sdl_MixAudio                     func(dst *uint8, src *uint8, format uint32, len uint32, volume float32) int32
	sdl_ConvertAudioSamples          func(src_spec *AudioSpec, src_data *uint8, src_len int32, dst_spec *AudioSpec, dst_data **uint8, dst_len *int32) int32
	sdl_GetAudioStreamDevice         func(stream uintptr) uint32
	sdl_CreateAudioStream            func(src_spec *AudioSpec, dst_spec *AudioSpec) uintptr
	sdl_GetAudioStreamProperties     func(stream uintptr) uintptr
	sdl_GetAudioStreamFormat         func(stream uintptr, src_spec *AudioSpec, dst_spec *AudioSpec) int32
	sdl_SetAudioStreamFormat         func(stream uintptr, src_spec *AudioSpec, dst_spec *AudioSpec) int32
	sdl_GetAudioStreamFrequencyRatio func(stream uintptr) float32
	sdl_SetAudioStreamFrequencyRatio func(stream uintptr, ratio float32) int32
	sdl_GetAudioStreamGain           func(stream uintptr) float32
	sdl_SetAudioStreamGain           func(stream uintptr, gain float32) int32
	sdl_GetAudioStreamInputChannelMap  func(stream uintptr, count *int32) uintptr
	sdl_GetAudioStreamOutputChannelMap func(stream uintptr, count *int32) uintptr
	sdl_SetAudioStreamInputChannelMap  func(stream uintptr, chmap uintptr, count int32) int32
	sdl_SetAudioStreamOutputChannelMap func(stream uintptr, chmap uintptr, count int32) int32
	sdl_PutAudioStreamData           func(stream uintptr, buf unsafe.Pointer, len int32) int32
	sdl_GetAudioStreamData           func(stream uintptr, buf unsafe.Pointer, len int32) int32
	sdl_GetAudioStreamAvailable      func(stream uintptr) int32
	sdl_GetAudioStreamQueued         func(stream uintptr) int32
	sdl_FlushAudioStream             func(stream uintptr) int32
	sdl_ClearAudioStream             func(stream uintptr) int32
	sdl_LockAudioStream              func(stream uintptr) int32
	sdl_UnlockAudioStream            func(stream uintptr) int32
	sdl_SetAudioStreamGetCallback    func(stream uintptr, callback uintptr, userdata unsafe.Pointer) int32
	sdl_SetAudioStreamPutCallback    func(stream uintptr, callback uintptr, userdata unsafe.Pointer) int32
	sdl_DestroyAudioStream           func(stream uintptr)
	sdl_PauseAudioDevice             func(dev uint32) int32
	sdl_ResumeAudioDevice            func(dev uint32) int32
	sdl_AudioDevicePaused            func(dev uint32) bool
	sdl_GetAudioDeviceGain           func(devid uint32) float32
	sdl_SetAudioDeviceGain           func(devid uint32, gain float32) int32
	sdl_CloseAudioDevice             func(devid uint32)
	sdl_BindAudioStreams             func(devid uint32, streams *uintptr, num_streams int32) int32
	sdl_BindAudioStream              func(devid uint32, stream uintptr) int32
	sdl_UnbindAudioStreams           func(streams *uintptr, num_streams int32)
	sdl_UnbindAudioStream            func(stream uintptr)
	sdl_GetAudioStreamBinding        func(stream uintptr) uint32
)

// Register audio function pointers
func registerAudioFunctions() {
	purego.RegisterLibFunc(&sdl_GetNumAudioDrivers, libSDL, "SDL_GetNumAudioDrivers")
	purego.RegisterLibFunc(&sdl_GetAudioDriver, libSDL, "SDL_GetAudioDriver")
	purego.RegisterLibFunc(&sdl_GetCurrentAudioDriver, libSDL, "SDL_GetCurrentAudioDriver")
	purego.RegisterLibFunc(&sdl_GetAudioPlaybackDevices, libSDL, "SDL_GetAudioPlaybackDevices")
	purego.RegisterLibFunc(&sdl_GetAudioRecordingDevices, libSDL, "SDL_GetAudioRecordingDevices")
	purego.RegisterLibFunc(&sdl_GetAudioDeviceName, libSDL, "SDL_GetAudioDeviceName")
	purego.RegisterLibFunc(&sdl_GetAudioDeviceFormat, libSDL, "SDL_GetAudioDeviceFormat")
	purego.RegisterLibFunc(&sdl_GetAudioDeviceChannelMap, libSDL, "SDL_GetAudioDeviceChannelMap")
	purego.RegisterLibFunc(&sdl_OpenAudioDevice, libSDL, "SDL_OpenAudioDevice")
	purego.RegisterLibFunc(&sdl_OpenAudioDeviceStream, libSDL, "SDL_OpenAudioDeviceStream")
	purego.RegisterLibFunc(&sdl_SetAudioPostmixCallback, libSDL, "SDL_SetAudioPostmixCallback")
	purego.RegisterLibFunc(&sdl_LoadWAV, libSDL, "SDL_LoadWAV")
	purego.RegisterLibFunc(&sdl_LoadWAV_IO, libSDL, "SDL_LoadWAV_IO")
	purego.RegisterLibFunc(&sdl_MixAudio, libSDL, "SDL_MixAudio")
	purego.RegisterLibFunc(&sdl_ConvertAudioSamples, libSDL, "SDL_ConvertAudioSamples")
	purego.RegisterLibFunc(&sdl_GetAudioStreamDevice, libSDL, "SDL_GetAudioStreamDevice")
	purego.RegisterLibFunc(&sdl_CreateAudioStream, libSDL, "SDL_CreateAudioStream")
	purego.RegisterLibFunc(&sdl_GetAudioStreamProperties, libSDL, "SDL_GetAudioStreamProperties")
	purego.RegisterLibFunc(&sdl_GetAudioStreamFormat, libSDL, "SDL_GetAudioStreamFormat")
	purego.RegisterLibFunc(&sdl_SetAudioStreamFormat, libSDL, "SDL_SetAudioStreamFormat")
	purego.RegisterLibFunc(&sdl_GetAudioStreamFrequencyRatio, libSDL, "SDL_GetAudioStreamFrequencyRatio")
	purego.RegisterLibFunc(&sdl_SetAudioStreamFrequencyRatio, libSDL, "SDL_SetAudioStreamFrequencyRatio")
	purego.RegisterLibFunc(&sdl_GetAudioStreamGain, libSDL, "SDL_GetAudioStreamGain")
	purego.RegisterLibFunc(&sdl_SetAudioStreamGain, libSDL, "SDL_SetAudioStreamGain")
	purego.RegisterLibFunc(&sdl_GetAudioStreamInputChannelMap, libSDL, "SDL_GetAudioStreamInputChannelMap")
	purego.RegisterLibFunc(&sdl_GetAudioStreamOutputChannelMap, libSDL, "SDL_GetAudioStreamOutputChannelMap")
	purego.RegisterLibFunc(&sdl_SetAudioStreamInputChannelMap, libSDL, "SDL_SetAudioStreamInputChannelMap")
	purego.RegisterLibFunc(&sdl_SetAudioStreamOutputChannelMap, libSDL, "SDL_SetAudioStreamOutputChannelMap")
	purego.RegisterLibFunc(&sdl_PutAudioStreamData, libSDL, "SDL_PutAudioStreamData")
	purego.RegisterLibFunc(&sdl_GetAudioStreamData, libSDL, "SDL_GetAudioStreamData")
	purego.RegisterLibFunc(&sdl_GetAudioStreamAvailable, libSDL, "SDL_GetAudioStreamAvailable")
	purego.RegisterLibFunc(&sdl_GetAudioStreamQueued, libSDL, "SDL_GetAudioStreamQueued")
	purego.RegisterLibFunc(&sdl_FlushAudioStream, libSDL, "SDL_FlushAudioStream")
	purego.RegisterLibFunc(&sdl_ClearAudioStream, libSDL, "SDL_ClearAudioStream")
	purego.RegisterLibFunc(&sdl_LockAudioStream, libSDL, "SDL_LockAudioStream")
	purego.RegisterLibFunc(&sdl_UnlockAudioStream, libSDL, "SDL_UnlockAudioStream")
	purego.RegisterLibFunc(&sdl_SetAudioStreamGetCallback, libSDL, "SDL_SetAudioStreamGetCallback")
	purego.RegisterLibFunc(&sdl_SetAudioStreamPutCallback, libSDL, "SDL_SetAudioStreamPutCallback")
	purego.RegisterLibFunc(&sdl_DestroyAudioStream, libSDL, "SDL_DestroyAudioStream")
	purego.RegisterLibFunc(&sdl_PauseAudioDevice, libSDL, "SDL_PauseAudioDevice")
	purego.RegisterLibFunc(&sdl_ResumeAudioDevice, libSDL, "SDL_ResumeAudioDevice")
	purego.RegisterLibFunc(&sdl_AudioDevicePaused, libSDL, "SDL_AudioDevicePaused")
	purego.RegisterLibFunc(&sdl_GetAudioDeviceGain, libSDL, "SDL_GetAudioDeviceGain")
	purego.RegisterLibFunc(&sdl_SetAudioDeviceGain, libSDL, "SDL_SetAudioDeviceGain")
	purego.RegisterLibFunc(&sdl_CloseAudioDevice, libSDL, "SDL_CloseAudioDevice")
	purego.RegisterLibFunc(&sdl_BindAudioStreams, libSDL, "SDL_BindAudioStreams")
	purego.RegisterLibFunc(&sdl_BindAudioStream, libSDL, "SDL_BindAudioStream")
	purego.RegisterLibFunc(&sdl_UnbindAudioStreams, libSDL, "SDL_UnbindAudioStreams")
	purego.RegisterLibFunc(&sdl_UnbindAudioStream, libSDL, "SDL_UnbindAudioStream")
	purego.RegisterLibFunc(&sdl_GetAudioStreamBinding, libSDL, "SDL_GetAudioStreamBinding")
}

// Audio driver functions

// GetNumAudioDrivers returns the number of built-in audio drivers.
func GetNumAudioDrivers() int32 {
	return sdl_GetNumAudioDrivers()
}

// GetAudioDriver returns the name of a built-in audio driver.
func GetAudioDriver(index int32) string {
	ptr := sdl_GetAudioDriver(index)
	if ptr == nil {
		return ""
	}
	return ptrToString(ptr)
}

// GetCurrentAudioDriver returns the name of the current audio driver.
func GetCurrentAudioDriver() string {
	ptr := sdl_GetCurrentAudioDriver()
	if ptr == nil {
		return ""
	}
	return ptrToString(ptr)
}

// Audio device functions

// GetAudioPlaybackDevices returns a list of available audio playback devices.
func GetAudioPlaybackDevices() ([]AudioDevice, error) {
	clearError()
	var count int32
	ptr := sdl_GetAudioPlaybackDevices(&count)
	if ptr == 0 {
		return nil, getError()
	}
	
	devices := make([]AudioDevice, count)
	deviceIDs := (*[1000]uint32)(unsafe.Pointer(ptr))[:count:count]
	
	for i, id := range deviceIDs {
		devices[i] = AudioDevice{ID: id}
	}
	
	return devices, nil
}

// GetAudioRecordingDevices returns a list of available audio recording devices.
func GetAudioRecordingDevices() ([]AudioDevice, error) {
	clearError()
	var count int32
	ptr := sdl_GetAudioRecordingDevices(&count)
	if ptr == 0 {
		return nil, getError()
	}
	
	devices := make([]AudioDevice, count)
	deviceIDs := (*[1000]uint32)(unsafe.Pointer(ptr))[:count:count]
	
	for i, id := range deviceIDs {
		devices[i] = AudioDevice{ID: id}
	}
	
	return devices, nil
}

// GetAudioDeviceName returns the human-readable name of a specific audio device.
func GetAudioDeviceName(deviceID uint32) string {
	ptr := sdl_GetAudioDeviceName(deviceID)
	if ptr == nil {
		return ""
	}
	return ptrToString(ptr)
}

// GetAudioDeviceFormat gets the preferred audio format of a specific audio device.
func GetAudioDeviceFormat(deviceID uint32) (AudioSpec, int32, error) {
	clearError()
	var spec AudioSpec
	var sampleFrames int32
	if result := sdl_GetAudioDeviceFormat(deviceID, &spec, &sampleFrames); result != 0 {
		return AudioSpec{}, 0, getError()
	}
	return spec, sampleFrames, nil
}

// OpenAudioDevice opens a specific audio device.
func OpenAudioDevice(deviceID uint32, spec *AudioSpec) (uint32, error) {
	clearError()
	result := sdl_OpenAudioDevice(deviceID, spec)
	if result == 0 {
		return 0, getError()
	}
	return result, nil
}

// CloseAudioDevice closes an opened audio device.
func CloseAudioDevice(deviceID uint32) {
	sdl_CloseAudioDevice(deviceID)
}

// PauseAudioDevice pauses audio playback on the specified device.
func PauseAudioDevice(deviceID uint32) error {
	clearError()
	if result := sdl_PauseAudioDevice(deviceID); result != 0 {
		return getError()
	}
	return nil
}

// ResumeAudioDevice resumes audio playback on the specified device.
func ResumeAudioDevice(deviceID uint32) error {
	clearError()
	if result := sdl_ResumeAudioDevice(deviceID); result != 0 {
		return getError()
	}
	return nil
}

// IsAudioDevicePaused checks if an audio device is paused.
func IsAudioDevicePaused(deviceID uint32) bool {
	return sdl_AudioDevicePaused(deviceID)
}

// GetAudioDeviceGain gets the gain of an audio device.
func GetAudioDeviceGain(deviceID uint32) float32 {
	return sdl_GetAudioDeviceGain(deviceID)
}

// SetAudioDeviceGain sets the gain of an audio device.
func SetAudioDeviceGain(deviceID uint32, gain float32) error {
	clearError()
	if result := sdl_SetAudioDeviceGain(deviceID, gain); result != 0 {
		return getError()
	}
	return nil
}

// Audio stream functions

// CreateAudioStream creates a new audio stream.
func CreateAudioStream(srcSpec, dstSpec *AudioSpec) (*AudioStream, error) {
	clearError()
	ptr := sdl_CreateAudioStream(srcSpec, dstSpec)
	if ptr == 0 {
		return nil, getError()
	}
	return &AudioStream{ptr: ptr}, nil
}

// AudioStream methods

// Destroy destroys the audio stream.
func (s *AudioStream) Destroy() {
	if s.ptr != 0 {
		sdl_DestroyAudioStream(s.ptr)
		s.ptr = 0
	}
}

// GetFormat gets the format of an audio stream.
func (s *AudioStream) GetFormat() (srcSpec, dstSpec AudioSpec, err error) {
	clearError()
	if result := sdl_GetAudioStreamFormat(s.ptr, &srcSpec, &dstSpec); result != 0 {
		return AudioSpec{}, AudioSpec{}, getError()
	}
	return srcSpec, dstSpec, nil
}

// SetFormat sets the format of an audio stream.
func (s *AudioStream) SetFormat(srcSpec, dstSpec *AudioSpec) error {
	clearError()
	if result := sdl_SetAudioStreamFormat(s.ptr, srcSpec, dstSpec); result != 0 {
		return getError()
	}
	return nil
}

// GetFrequencyRatio gets the frequency ratio of an audio stream.
func (s *AudioStream) GetFrequencyRatio() float32 {
	return sdl_GetAudioStreamFrequencyRatio(s.ptr)
}

// SetFrequencyRatio sets the frequency ratio of an audio stream.
func (s *AudioStream) SetFrequencyRatio(ratio float32) error {
	clearError()
	if result := sdl_SetAudioStreamFrequencyRatio(s.ptr, ratio); result != 0 {
		return getError()
	}
	return nil
}

// GetGain gets the gain of an audio stream.
func (s *AudioStream) GetGain() float32 {
	return sdl_GetAudioStreamGain(s.ptr)
}

// SetGain sets the gain of an audio stream.
func (s *AudioStream) SetGain(gain float32) error {
	clearError()
	if result := sdl_SetAudioStreamGain(s.ptr, gain); result != 0 {
		return getError()
	}
	return nil
}

// PutData adds data to be converted/resampled to the stream.
func (s *AudioStream) PutData(buf unsafe.Pointer, length int32) error {
	clearError()
	if result := sdl_PutAudioStreamData(s.ptr, buf, length); result != 0 {
		return getError()
	}
	return nil
}

// GetData gets converted/resampled data from the stream.
func (s *AudioStream) GetData(buf unsafe.Pointer, length int32) (int32, error) {
	clearError()
	result := sdl_GetAudioStreamData(s.ptr, buf, length)
	if result < 0 {
		return 0, getError()
	}
	return result, nil
}

// GetAvailable gets the number of converted/resampled bytes available.
func (s *AudioStream) GetAvailable() int32 {
	return sdl_GetAudioStreamAvailable(s.ptr)
}

// GetQueued gets the number of bytes currently queued.
func (s *AudioStream) GetQueued() int32 {
	return sdl_GetAudioStreamQueued(s.ptr)
}

// Flush tells the stream that you're done sending data.
func (s *AudioStream) Flush() error {
	clearError()
	if result := sdl_FlushAudioStream(s.ptr); result != 0 {
		return getError()
	}
	return nil
}

// Clear clears any pending data in the stream.
func (s *AudioStream) Clear() error {
	clearError()
	if result := sdl_ClearAudioStream(s.ptr); result != 0 {
		return getError()
	}
	return nil
}

// Lock locks an audio stream for serialized access.
func (s *AudioStream) Lock() error {
	clearError()
	if result := sdl_LockAudioStream(s.ptr); result != 0 {
		return getError()
	}
	return nil
}

// Unlock unlocks an audio stream for serialized access.
func (s *AudioStream) Unlock() error {
	clearError()
	if result := sdl_UnlockAudioStream(s.ptr); result != 0 {
		return getError()
	}
	return nil
}

// BindToDevice binds an audio stream to an audio device.
func (s *AudioStream) BindToDevice(deviceID uint32) error {
	clearError()
	if result := sdl_BindAudioStream(deviceID, s.ptr); result != 0 {
		return getError()
	}
	return nil
}

// Unbind unbinds an audio stream from its audio device.
func (s *AudioStream) Unbind() {
	sdl_UnbindAudioStream(s.ptr)
}

// GetBinding gets the audio device bound to an audio stream.
func (s *AudioStream) GetBinding() uint32 {
	return sdl_GetAudioStreamBinding(s.ptr)
}

// Audio file loading

// LoadWAV loads a WAVE file into memory.
func LoadWAV(path string) (AudioSpec, []uint8, error) {
	clearError()
	pathPtr := stringToPtr(path)
	var spec AudioSpec
	var audioBuffer *uint8
	var audioLength uint32
	
	if result := sdl_LoadWAV(pathPtr, &spec, &audioBuffer, &audioLength); result != 0 {
		return AudioSpec{}, nil, getError()
	}
	
	// Convert C array to Go slice
	audioData := (*[1 << 30]uint8)(unsafe.Pointer(audioBuffer))[:audioLength:audioLength]
	result := make([]uint8, audioLength)
	copy(result, audioData)
	
	// Free the original buffer (would need SDL_free but we'll skip for now)
	
	return spec, result, nil
}

// Audio mixing

// MixAudio mixes audio data in a specified format.
func MixAudio(dst, src []uint8, format uint32, volume float32) error {
	clearError()
	if len(dst) != len(src) {
		return Error{msg: "destination and source buffers must be the same length"}
	}
	
	if len(dst) == 0 {
		return nil
	}
	
	if result := sdl_MixAudio(&dst[0], &src[0], format, uint32(len(dst)), volume); result != 0 {
		return getError()
	}
	return nil
}

// ConvertAudioSamples converts audio samples to a different format.
func ConvertAudioSamples(srcSpec *AudioSpec, srcData []uint8, dstSpec *AudioSpec) ([]uint8, error) {
	clearError()
	var dstData *uint8
	var dstLength int32
	
	if result := sdl_ConvertAudioSamples(srcSpec, &srcData[0], int32(len(srcData)), dstSpec, &dstData, &dstLength); result != 0 {
		return nil, getError()
	}
	
	// Convert C array to Go slice
	result := (*[1 << 30]uint8)(unsafe.Pointer(dstData))[:dstLength:dstLength]
	output := make([]uint8, dstLength)
	copy(output, result)
	
	// Free the original buffer (would need SDL_free but we'll skip for now)
	
	return output, nil
}

// AudioDevice methods

// GetName returns the human-readable name of the audio device.
func (d *AudioDevice) GetName() string {
	return GetAudioDeviceName(d.ID)
}

// GetFormat gets the preferred audio format of the audio device.
func (d *AudioDevice) GetFormat() (AudioSpec, int32, error) {
	return GetAudioDeviceFormat(d.ID)
}

// Open opens the audio device.
func (d *AudioDevice) Open(spec *AudioSpec) (uint32, error) {
	return OpenAudioDevice(d.ID, spec)
}

// Close closes the audio device.
func (d *AudioDevice) Close() {
	CloseAudioDevice(d.ID)
}

// Pause pauses audio playback on the device.
func (d *AudioDevice) Pause() error {
	return PauseAudioDevice(d.ID)
}

// Resume resumes audio playback on the device.
func (d *AudioDevice) Resume() error {
	return ResumeAudioDevice(d.ID)
}

// IsPaused checks if the audio device is paused.
func (d *AudioDevice) IsPaused() bool {
	return IsAudioDevicePaused(d.ID)
}

// GetGain gets the gain of the audio device.
func (d *AudioDevice) GetGain() float32 {
	return GetAudioDeviceGain(d.ID)
}

// SetGain sets the gain of the audio device.
func (d *AudioDevice) SetGain(gain float32) error {
	return SetAudioDeviceGain(d.ID, gain)
}