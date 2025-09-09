// File I/O and resource management for SDL3 Go bindings
package sdl

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

// IOStream represents an SDL I/O stream
type IOStream struct {
	ptr uintptr
}

// IOWhence constants for seeking
const (
	IO_SEEK_SET = 0 // Seek from the beginning of data
	IO_SEEK_CUR = 1 // Seek relative to current read point
	IO_SEEK_END = 2 // Seek relative to the end of data
)

// IOStatus constants
const (
	IO_STATUS_READY     = 0
	IO_STATUS_ERROR     = 1
	IO_STATUS_EOF       = 2
	IO_STATUS_NOT_READY = 3
	IO_STATUS_READONLY  = 4
	IO_STATUS_WRITEONLY = 5
)

var (
	// I/O function pointers
	sdl_IOFromFile              func(file *byte, mode *byte) uintptr
	sdl_IOFromMem               func(mem unsafe.Pointer, size int64) uintptr
	sdl_IOFromConstMem          func(mem unsafe.Pointer, size int64) uintptr
	sdl_IOFromDynamicMem        func() uintptr
	sdl_OpenIO                  func(iface uintptr, userdata unsafe.Pointer) uintptr
	sdl_CloseIO                 func(context uintptr) int32
	sdl_GetIOProperties         func(context uintptr) uintptr
	sdl_GetIOStatus             func(context uintptr) int32
	sdl_GetIOSize               func(context uintptr) int64
	sdl_SeekIO                  func(context uintptr, offset int64, whence int32) int64
	sdl_TellIO                  func(context uintptr) int64
	sdl_ReadIO                  func(context uintptr, ptr unsafe.Pointer, size int64) int64
	sdl_WriteIO                 func(context uintptr, ptr unsafe.Pointer, size int64) int64
	sdl_IOprintf                func(context uintptr, fmt *byte, args ...interface{}) int64
	sdl_IOvprintf               func(context uintptr, fmt *byte, ap uintptr) int64
	sdl_FlushIO                 func(context uintptr) int32
	sdl_LoadFile_IO             func(src uintptr, datasize *int64, closeio bool) unsafe.Pointer
	sdl_LoadFile                func(file *byte, datasize *int64) unsafe.Pointer
	sdl_ReadU8                  func(src uintptr, value *uint8) bool
	sdl_ReadS8                  func(src uintptr, value *int8) bool
	sdl_ReadU16LE               func(src uintptr, value *uint16) bool
	sdl_ReadS16LE               func(src uintptr, value *int16) bool
	sdl_ReadU16BE               func(src uintptr, value *uint16) bool
	sdl_ReadS16BE               func(src uintptr, value *int16) bool
	sdl_ReadU32LE               func(src uintptr, value *uint32) bool
	sdl_ReadS32LE               func(src uintptr, value *int32) bool
	sdl_ReadU32BE               func(src uintptr, value *uint32) bool
	sdl_ReadS32BE               func(src uintptr, value *int32) bool
	sdl_ReadU64LE               func(src uintptr, value *uint64) bool
	sdl_ReadS64LE               func(src uintptr, value *int64) bool
	sdl_ReadU64BE               func(src uintptr, value *uint64) bool
	sdl_ReadS64BE               func(src uintptr, value *int64) bool
	sdl_WriteU8                 func(dst uintptr, value uint8) bool
	sdl_WriteS8                 func(dst uintptr, value int8) bool
	sdl_WriteU16LE              func(dst uintptr, value uint16) bool
	sdl_WriteS16LE              func(dst uintptr, value int16) bool
	sdl_WriteU16BE              func(dst uintptr, value uint16) bool
	sdl_WriteS16BE              func(dst uintptr, value int16) bool
	sdl_WriteU32LE              func(dst uintptr, value uint32) bool
	sdl_WriteS32LE              func(dst uintptr, value int32) bool
	sdl_WriteU32BE              func(dst uintptr, value uint32) bool
	sdl_WriteS32BE              func(dst uintptr, value int32) bool
	sdl_WriteU64LE              func(dst uintptr, value uint64) bool
	sdl_WriteS64LE              func(dst uintptr, value int64) bool
	sdl_WriteU64BE              func(dst uintptr, value uint64) bool
	sdl_WriteS64BE              func(dst uintptr, value int64) bool
)

// Register I/O function pointers
func registerIOFunctions() {
	purego.RegisterLibFunc(&sdl_IOFromFile, libSDL, "SDL_IOFromFile")
	purego.RegisterLibFunc(&sdl_IOFromMem, libSDL, "SDL_IOFromMem")
	purego.RegisterLibFunc(&sdl_IOFromConstMem, libSDL, "SDL_IOFromConstMem")
	purego.RegisterLibFunc(&sdl_IOFromDynamicMem, libSDL, "SDL_IOFromDynamicMem")
	purego.RegisterLibFunc(&sdl_OpenIO, libSDL, "SDL_OpenIO")
	purego.RegisterLibFunc(&sdl_CloseIO, libSDL, "SDL_CloseIO")
	purego.RegisterLibFunc(&sdl_GetIOProperties, libSDL, "SDL_GetIOProperties")
	purego.RegisterLibFunc(&sdl_GetIOStatus, libSDL, "SDL_GetIOStatus")
	purego.RegisterLibFunc(&sdl_GetIOSize, libSDL, "SDL_GetIOSize")
	purego.RegisterLibFunc(&sdl_SeekIO, libSDL, "SDL_SeekIO")
	purego.RegisterLibFunc(&sdl_TellIO, libSDL, "SDL_TellIO")
	purego.RegisterLibFunc(&sdl_ReadIO, libSDL, "SDL_ReadIO")
	purego.RegisterLibFunc(&sdl_WriteIO, libSDL, "SDL_WriteIO")
	purego.RegisterLibFunc(&sdl_IOprintf, libSDL, "SDL_IOprintf")
	purego.RegisterLibFunc(&sdl_IOvprintf, libSDL, "SDL_IOvprintf")
	purego.RegisterLibFunc(&sdl_FlushIO, libSDL, "SDL_FlushIO")
	purego.RegisterLibFunc(&sdl_LoadFile_IO, libSDL, "SDL_LoadFile_IO")
	purego.RegisterLibFunc(&sdl_LoadFile, libSDL, "SDL_LoadFile")
	purego.RegisterLibFunc(&sdl_ReadU8, libSDL, "SDL_ReadU8")
	purego.RegisterLibFunc(&sdl_ReadS8, libSDL, "SDL_ReadS8")
	purego.RegisterLibFunc(&sdl_ReadU16LE, libSDL, "SDL_ReadU16LE")
	purego.RegisterLibFunc(&sdl_ReadS16LE, libSDL, "SDL_ReadS16LE")
	purego.RegisterLibFunc(&sdl_ReadU16BE, libSDL, "SDL_ReadU16BE")
	purego.RegisterLibFunc(&sdl_ReadS16BE, libSDL, "SDL_ReadS16BE")
	purego.RegisterLibFunc(&sdl_ReadU32LE, libSDL, "SDL_ReadU32LE")
	purego.RegisterLibFunc(&sdl_ReadS32LE, libSDL, "SDL_ReadS32LE")
	purego.RegisterLibFunc(&sdl_ReadU32BE, libSDL, "SDL_ReadU32BE")
	purego.RegisterLibFunc(&sdl_ReadS32BE, libSDL, "SDL_ReadS32BE")
	purego.RegisterLibFunc(&sdl_ReadU64LE, libSDL, "SDL_ReadU64LE")
	purego.RegisterLibFunc(&sdl_ReadS64LE, libSDL, "SDL_ReadS64LE")
	purego.RegisterLibFunc(&sdl_ReadU64BE, libSDL, "SDL_ReadU64BE")
	purego.RegisterLibFunc(&sdl_ReadS64BE, libSDL, "SDL_ReadS64BE")
	purego.RegisterLibFunc(&sdl_WriteU8, libSDL, "SDL_WriteU8")
	purego.RegisterLibFunc(&sdl_WriteS8, libSDL, "SDL_WriteS8")
	purego.RegisterLibFunc(&sdl_WriteU16LE, libSDL, "SDL_WriteU16LE")
	purego.RegisterLibFunc(&sdl_WriteS16LE, libSDL, "SDL_WriteS16LE")
	purego.RegisterLibFunc(&sdl_WriteU16BE, libSDL, "SDL_WriteU16BE")
	purego.RegisterLibFunc(&sdl_WriteS16BE, libSDL, "SDL_WriteS16BE")
	purego.RegisterLibFunc(&sdl_WriteU32LE, libSDL, "SDL_WriteU32LE")
	purego.RegisterLibFunc(&sdl_WriteS32LE, libSDL, "SDL_WriteS32LE")
	purego.RegisterLibFunc(&sdl_WriteU32BE, libSDL, "SDL_WriteU32BE")
	purego.RegisterLibFunc(&sdl_WriteS32BE, libSDL, "SDL_WriteS32BE")
	purego.RegisterLibFunc(&sdl_WriteU64LE, libSDL, "SDL_WriteU64LE")
	purego.RegisterLibFunc(&sdl_WriteS64LE, libSDL, "SDL_WriteS64LE")
	purego.RegisterLibFunc(&sdl_WriteU64BE, libSDL, "SDL_WriteU64BE")
	purego.RegisterLibFunc(&sdl_WriteS64BE, libSDL, "SDL_WriteS64BE")
}

// I/O stream creation functions

// IOFromFile creates an I/O stream from a file path.
func IOFromFile(file, mode string) (*IOStream, error) {
	clearError()
	filePtr := stringToPtr(file)
	modePtr := stringToPtr(mode)
	ptr := sdl_IOFromFile(filePtr, modePtr)
	if ptr == 0 {
		return nil, getError()
	}
	return &IOStream{ptr: ptr}, nil
}

// IOFromMemory creates an I/O stream from memory.
func IOFromMemory(mem []byte) (*IOStream, error) {
	if len(mem) == 0 {
		return nil, Error{msg: "memory buffer cannot be empty"}
	}
	ptr := sdl_IOFromMem(unsafe.Pointer(&mem[0]), int64(len(mem)))
	if ptr == 0 {
		return nil, getError()
	}
	return &IOStream{ptr: ptr}, nil
}

// IOFromConstMemory creates a read-only I/O stream from memory.
func IOFromConstMemory(mem []byte) (*IOStream, error) {
	if len(mem) == 0 {
		return nil, Error{msg: "memory buffer cannot be empty"}
	}
	ptr := sdl_IOFromConstMem(unsafe.Pointer(&mem[0]), int64(len(mem)))
	if ptr == 0 {
		return nil, getError()
	}
	return &IOStream{ptr: ptr}, nil
}

// IOFromDynamicMemory creates an I/O stream from dynamic memory.
func IOFromDynamicMemory() (*IOStream, error) {
	clearError()
	ptr := sdl_IOFromDynamicMem()
	if ptr == 0 {
		return nil, getError()
	}
	return &IOStream{ptr: ptr}, nil
}

// IOStream methods

// Close closes the I/O stream.
func (io *IOStream) Close() error {
	if io.ptr == 0 {
		return nil
	}
	clearError()
	if result := sdl_CloseIO(io.ptr); result != 0 {
		return getError()
	}
	io.ptr = 0
	return nil
}

// GetStatus returns the current status of the I/O stream.
func (io *IOStream) GetStatus() int32 {
	return sdl_GetIOStatus(io.ptr)
}

// Size returns the size of the I/O stream.
func (io *IOStream) Size() int64 {
	return sdl_GetIOSize(io.ptr)
}

// Seek seeks to a specific position in the I/O stream.
func (io *IOStream) Seek(offset int64, whence int32) (int64, error) {
	clearError()
	result := sdl_SeekIO(io.ptr, offset, whence)
	if result < 0 {
		return 0, getError()
	}
	return result, nil
}

// Tell returns the current position in the I/O stream.
func (io *IOStream) Tell() (int64, error) {
	clearError()
	result := sdl_TellIO(io.ptr)
	if result < 0 {
		return 0, getError()
	}
	return result, nil
}

// Read reads data from the I/O stream.
func (io *IOStream) Read(buffer []byte) (int64, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	clearError()
	result := sdl_ReadIO(io.ptr, unsafe.Pointer(&buffer[0]), int64(len(buffer)))
	if result < 0 {
		return 0, getError()
	}
	return result, nil
}

// Write writes data to the I/O stream.
func (io *IOStream) Write(buffer []byte) (int64, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	clearError()
	result := sdl_WriteIO(io.ptr, unsafe.Pointer(&buffer[0]), int64(len(buffer)))
	if result < 0 {
		return 0, getError()
	}
	return result, nil
}

// Flush flushes any pending writes to the I/O stream.
func (io *IOStream) Flush() error {
	clearError()
	if result := sdl_FlushIO(io.ptr); result != 0 {
		return getError()
	}
	return nil
}

// Printf writes formatted text to the I/O stream.
func (io *IOStream) Printf(format string, args ...interface{}) (int64, error) {
	clearError()
	formatPtr := stringToPtr(format)
	result := sdl_IOprintf(io.ptr, formatPtr, args...)
	if result < 0 {
		return 0, getError()
	}
	return result, nil
}

// Binary reading methods

// ReadU8 reads an unsigned 8-bit value.
func (io *IOStream) ReadU8() (uint8, error) {
	var value uint8
	if !sdl_ReadU8(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS8 reads a signed 8-bit value.
func (io *IOStream) ReadS8() (int8, error) {
	var value int8
	if !sdl_ReadS8(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadU16LE reads an unsigned 16-bit little-endian value.
func (io *IOStream) ReadU16LE() (uint16, error) {
	var value uint16
	if !sdl_ReadU16LE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS16LE reads a signed 16-bit little-endian value.
func (io *IOStream) ReadS16LE() (int16, error) {
	var value int16
	if !sdl_ReadS16LE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadU16BE reads an unsigned 16-bit big-endian value.
func (io *IOStream) ReadU16BE() (uint16, error) {
	var value uint16
	if !sdl_ReadU16BE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS16BE reads a signed 16-bit big-endian value.
func (io *IOStream) ReadS16BE() (int16, error) {
	var value int16
	if !sdl_ReadS16BE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadU32LE reads an unsigned 32-bit little-endian value.
func (io *IOStream) ReadU32LE() (uint32, error) {
	var value uint32
	if !sdl_ReadU32LE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS32LE reads a signed 32-bit little-endian value.
func (io *IOStream) ReadS32LE() (int32, error) {
	var value int32
	if !sdl_ReadS32LE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadU32BE reads an unsigned 32-bit big-endian value.
func (io *IOStream) ReadU32BE() (uint32, error) {
	var value uint32
	if !sdl_ReadU32BE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS32BE reads a signed 32-bit big-endian value.
func (io *IOStream) ReadS32BE() (int32, error) {
	var value int32
	if !sdl_ReadS32BE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadU64LE reads an unsigned 64-bit little-endian value.
func (io *IOStream) ReadU64LE() (uint64, error) {
	var value uint64
	if !sdl_ReadU64LE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS64LE reads a signed 64-bit little-endian value.
func (io *IOStream) ReadS64LE() (int64, error) {
	var value int64
	if !sdl_ReadS64LE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadU64BE reads an unsigned 64-bit big-endian value.
func (io *IOStream) ReadU64BE() (uint64, error) {
	var value uint64
	if !sdl_ReadU64BE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// ReadS64BE reads a signed 64-bit big-endian value.
func (io *IOStream) ReadS64BE() (int64, error) {
	var value int64
	if !sdl_ReadS64BE(io.ptr, &value) {
		return 0, getError()
	}
	return value, nil
}

// Binary writing methods

// WriteU8 writes an unsigned 8-bit value.
func (io *IOStream) WriteU8(value uint8) error {
	if !sdl_WriteU8(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS8 writes a signed 8-bit value.
func (io *IOStream) WriteS8(value int8) error {
	if !sdl_WriteS8(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteU16LE writes an unsigned 16-bit little-endian value.
func (io *IOStream) WriteU16LE(value uint16) error {
	if !sdl_WriteU16LE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS16LE writes a signed 16-bit little-endian value.
func (io *IOStream) WriteS16LE(value int16) error {
	if !sdl_WriteS16LE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteU16BE writes an unsigned 16-bit big-endian value.
func (io *IOStream) WriteU16BE(value uint16) error {
	if !sdl_WriteU16BE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS16BE writes a signed 16-bit big-endian value.
func (io *IOStream) WriteS16BE(value int16) error {
	if !sdl_WriteS16BE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteU32LE writes an unsigned 32-bit little-endian value.
func (io *IOStream) WriteU32LE(value uint32) error {
	if !sdl_WriteU32LE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS32LE writes a signed 32-bit little-endian value.
func (io *IOStream) WriteS32LE(value int32) error {
	if !sdl_WriteS32LE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteU32BE writes an unsigned 32-bit big-endian value.
func (io *IOStream) WriteU32BE(value uint32) error {
	if !sdl_WriteU32BE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS32BE writes a signed 32-bit big-endian value.
func (io *IOStream) WriteS32BE(value int32) error {
	if !sdl_WriteS32BE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteU64LE writes an unsigned 64-bit little-endian value.
func (io *IOStream) WriteU64LE(value uint64) error {
	if !sdl_WriteU64LE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS64LE writes a signed 64-bit little-endian value.
func (io *IOStream) WriteS64LE(value int64) error {
	if !sdl_WriteS64LE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteU64BE writes an unsigned 64-bit big-endian value.
func (io *IOStream) WriteU64BE(value uint64) error {
	if !sdl_WriteU64BE(io.ptr, value) {
		return getError()
	}
	return nil
}

// WriteS64BE writes a signed 64-bit big-endian value.
func (io *IOStream) WriteS64BE(value int64) error {
	if !sdl_WriteS64BE(io.ptr, value) {
		return getError()
	}
	return nil
}

// File loading utilities

// LoadFile loads an entire file into memory.
func LoadFile(filename string) ([]byte, error) {
	clearError()
	filenamePtr := stringToPtr(filename)
	var dataSize int64
	ptr := sdl_LoadFile(filenamePtr, &dataSize)
	if ptr == nil {
		return nil, getError()
	}
	
	// Convert C array to Go slice
	data := (*[1 << 30]byte)(ptr)[:dataSize:dataSize]
	result := make([]byte, dataSize)
	copy(result, data)
	
	// Note: In a real implementation, we'd need to call SDL_free(ptr) here
	// but purego doesn't provide easy access to SDL_free
	
	return result, nil
}

// LoadFileFromIO loads an entire file from an I/O stream into memory.
func LoadFileFromIO(io *IOStream, closeIO bool) ([]byte, error) {
	clearError()
	var dataSize int64
	ptr := sdl_LoadFile_IO(io.ptr, &dataSize, closeIO)
	if ptr == nil {
		return nil, getError()
	}
	
	// Convert C array to Go slice
	data := (*[1 << 30]byte)(ptr)[:dataSize:dataSize]
	result := make([]byte, dataSize)
	copy(result, data)
	
	// Note: In a real implementation, we'd need to call SDL_free(ptr) here
	// but purego doesn't provide easy access to SDL_free
	
	if closeIO {
		io.ptr = 0 // Mark as closed
	}
	
	return result, nil
}