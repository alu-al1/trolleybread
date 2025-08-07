package main

import (
	"fmt"
	libnesbus "github.com/mtojek/nes-emulator/bus"
)

type sharedMem struct {
	Mask uint8
	Mem  []uint8
}

// Read implements bus.ReadableWriteable.
func (sm *sharedMem) Read(addr uint16) uint8 {
	return sm.Mem[addr&uint16(sm.Mask)]
}

// Write implements bus.ReadableWriteable.
func (sm *sharedMem) Write(addr uint16, data uint8) {

	// fmt.Printf("sharedMem write to shared mem: 0x%X : 0x%X %c \n", addr, data, rune(data))

	sm.Mem[addr&uint16(sm.Mask)] = data

}

func (sm *sharedMem) Print() {
	for i, b := range sm.Mem {
		fmt.Printf("%02X ", b)

		if i%32 == 0 {
			fmt.Printf("\n0x%X: ", i)

		}
	}
	fmt.Println()
}

func NewSharedMem(mask uint8, z int) *sharedMem {
	return &sharedMem{
		Mask: mask,
		Mem:  make([]uint8, z),
	}
}

var _ libnesbus.ReadableWriteable = &sharedMem{}
