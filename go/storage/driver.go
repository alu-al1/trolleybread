package main

import (
	"fmt"

	libnesapu "github.com/mtojek/nes-emulator/apu" //we don't really need that unless IRQ is involved
	libnesbus "github.com/mtojek/nes-emulator/bus"
	libnescart "github.com/mtojek/nes-emulator/cartridge"
	libnescpu "github.com/mtojek/nes-emulator/cpu"
	libnesmemory "github.com/mtojek/nes-emulator/memory"
	libnesppu "github.com/mtojek/nes-emulator/ppu"
)

const (
	TO_WRITE uint8 = 0b01000000
	TO_READ  uint8 = ^TO_WRITE

	REQUEST   uint8 = 0b00000001
	DONE_MASK uint8 = ^REQUEST
)

type lessNES struct {
	SystemClock uint64

	CpuBus *libnesbus.Bus
	PpuBus *libnesbus.Bus

	Cpu *libnescpu.CPU6502
	Ppu *libnesppu.PPU2C02
	Apu *libnesapu.APU2303
}

var (
	cpuBus libnesbus.Bus
	ppuBus libnesbus.Bus
)

func Create() *lessNES {

	aCPU := libnescpu.Create(&cpuBus)
	anAPU := libnesapu.Create(&cpuBus, aCPU)
	aPPU := libnesppu.Create(&cpuBus, &ppuBus, aCPU)

	cpuBus.Connect(0x4000, 0x4013, anAPU)
	cpuBus.Connect(0x4015, 0x4015, anAPU)

	cpuBus.Connect(0x0000, 0x1FFF, libnesmemory.CreateMirroring(libnesmemory.CreateMemory(), 0x0000, 0x07FF))

	var cpuBusConnector = aPPU.CPUBusConnector()
	cpuBus.Connect(0x2000, 0x3FFF, libnesmemory.CreateMirroring(cpuBusConnector, 0x2000, 0x07))
	cpuBus.Connect(0x4014, 0x4014, cpuBusConnector)

	ppuBusConnector := aPPU.PPUBusConnector()
	ppuBus.Connect(0x2000, 0x3EFF, libnesmemory.CreateMirroring(ppuBusConnector, 0x2000, 0x0FFF))
	ppuBus.Connect(0x3F00, 0x3FFF, libnesmemory.CreateMirroring(ppuBusConnector, 0x3F00, 0x1F))

	return &lessNES{
		CpuBus: &cpuBus,
		PpuBus: &ppuBus,

		Cpu: aCPU,
		Ppu: aPPU,
		Apu: anAPU,
	}
}
func (ln *lessNES) Insert(cart *libnescart.Cartridge) {
	cart.ConnectTo(ln.CpuBus, ln.PpuBus)
	ln.Ppu.SetMirroring(cart)
}

func (ln *lessNES) Reset() {
	ln.Cpu.Reset()
	ln.Ppu.Reset()
	ln.SystemClock = 0
}

func (ln *lessNES) Clock() {
	ln.Ppu.Clock()
	if ln.SystemClock%3 == 0 {
		ln.Cpu.Clock()
		ln.Apu.Clock()
	}

	if ln.Ppu.TriggerNMI {
		ln.Ppu.TriggerNMI = false
		ln.Cpu.NMI()
	}

	ln.SystemClock++
}

func (ln *lessNES) Run(until chan struct{}) {

	for {
		select {
		case <-until:
			return
		default:
			ln.Clock()
		}
	}
}

func (ln *lessNES) write(where *fatishPtr, what interface{}) error {
	if where == nil {
		return fmt.Errorf("no fatish pointer given")
	} else if what == nil {
		return fmt.Errorf("data cannot be nil")
	}

	addr := where.Start
	if addr == 0 {
		return fmt.Errorf("address cannot be 0")
	}

	switch v := what.(type) {
	case uint8:
		ln.CpuBus.Write(uint16(addr), v)
	case int:
		ln.CpuBus.Write(uint16(addr), uint8(v)) //TODO: more checks
	case rune:
		ln.CpuBus.Write(uint16(addr), uint8(v)) //TODO: more checks
	default:
		return fmt.Errorf("cannot write such data right now: %T %+v", v, v)
	}

	return nil
}

func (ln *lessNES) read(where *fatishPtr, len int) (interface{}, error) {
	if where == nil {
		return nil, fmt.Errorf("no fatish pointer given")
	} else if len == 0 {
		return nil, fmt.Errorf("len of 0 is not supported right now")
	}

	addr := uint16(where.Start)
	if addr == 0 {
		return nil, fmt.Errorf("address cannot be 0")
	}

	if len == 1 {
		return ln.CpuBus.Read(addr), nil
	} else {
		buf := make([]uint8, len)
		for i := range buf {
			buf[i] = ln.CpuBus.Read(addr + uint16(i))
			if buf[i] == 0 {
				break
			}
		}
		return buf, nil
	}
}
