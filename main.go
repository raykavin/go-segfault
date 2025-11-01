package main

import (
	"reflect"
	"runtime"
	"unsafe"
)

// WARNING: This example is intentionally dangerous. 
// It corrupts memory and will probably panic/segfault. 
// DO NOT run on machines production nor in environments with important data.

//go:noinline
func corruptMemory() {
	// Allocates a small legitimate buffer
	buf := make([]byte, 1)

	// Get the slice header and change the len/cap to huge values.
	// This is UB (undefined behavior), but demonstrates how to use
	// unsafe/reflect to forge a "giant" slice pointing to a
	// small backing array.
	hdr := (*reflect.SliceHeader)(unsafe.Pointer(&buf))

	// increase 'Len' and 'Cap' to large values ​​(1<<30 bytes ~ 1 GiB)
	hdr.Len = 1 << 30
	hdr.Cap = 1 << 30

	// Now we use pointer arithmetic to write at a very offset
	// far this will overwrite arbitrary memory and probably cause crash.
	for i := 0; i < 5; i++ {
		// large index to write far beyond the actual backing array
		offset := uintptr(1 << 28) // ~268M
		p := unsafe.Pointer(hdr.Data + offset)
		// writes a byte to arbitrary memory
		*(*byte)(p) = 0xFF
	}
}

func main() {
	// goroutine that forces GC constantly increases the probability of
	// exposure of problems with the garbage collector / stacks.
	go func() {
		for {
			runtime.GC()
		}
	}()

	// Infinite loop calling unsafe function
	for {
		corruptMemory()
	}
}
