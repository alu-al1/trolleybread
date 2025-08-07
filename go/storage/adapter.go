package main

//TODO: alu: split into several packages
import (
	"fmt"
	"time"

	libnescart "github.com/mtojek/nes-emulator/cartridge"
)

type NEStorage struct {
	Storage *lessNES

	//TODO: relatively small so can be stored without ptr
	state *fatishPtr
	id    *fatishPtr
	buf   *fatishPtr

	start uint16
	end   uint16

	connected chan struct{}
	done      chan struct{}
}

// Close implements IStorage.
func (ns *NEStorage) Close() error {
	ns.done <- struct{}{}
	return nil
}

func (ns *NEStorage) is_connected() bool {
	return ns.Storage.CpuBus.Read(ns.start) > 0 || ns.Storage.CpuBus.Read(ns.start+1) > 0
}

// Connect implements IStorage.
func (ns *NEStorage) Connect(host string, to time.Duration) error {
	if ns.is_connected() {
		return nil
	}

	path := host

	var cartridge *libnescart.Cartridge
	var err error

	cartridge, err = libnescart.Load(path)
	if err != nil {
		return err
	}

	ns.Storage.Insert(cartridge)
	ns.Storage.Reset()

	go ns.Storage.Run(ns.done)
	go func(connected chan struct{}, to time.Duration) {

		busywait := func() bool {
			if !ns.is_connected() {

				return false
			} else {
				connected <- struct{}{}
				return true
			}
		}

		if to > 0 {
			for {
				select {
				case <-time.After(to):
					return
				default:
					if busywait() {
						break
					}
					time.Sleep(time.Millisecond * 300)
				}
			}
		} else {
			for {
				if busywait() {
					break
				}
				time.Sleep(time.Millisecond * 300)
			}
		}
	}(ns.connected, to)

	defer ns.AfterConnect()

	//TODO: alu: subtract elapsed time before this moment from to
	if to != 0 {
		select {
		case <-ns.connected:
			return nil
		case <-time.After(to):
			return fmt.Errorf("timeout: No message received within %v", to)
		}
	} else {
		<-ns.connected
	}

	return nil
}

// mb move to driver?
func (ns *NEStorage) AfterConnect() error {
	//just pretend for now that we read it from the source
	if !ns.is_connected() {
		return fmt.Errorf("not connected but after connect is called")
	}

	var err error
	var cur uint16 = 0

	cur = ns.start

	if ns.state, err = ns.getfptr(cur, cur+1); err != nil {
		return err
	} else {
		cur++
	}

	cur++

	if ns.buf, err = ns.getfptr(cur, cur+1); err != nil {
		return err
	} else {
		cur++
	}

	cur++

	if ns.id, err = ns.getfptr(cur, cur+1); err != nil {
		return err
	} else {
		cur++
	}

	return nil

}

func (ns *NEStorage) GetIdAddr() (uint8, error) {
	if res, err := ns.Storage.read(ns.buf, 1); err != nil {
		return 0, err
	} else {
		return res.(uint8), nil
	}
}
func (ns *NEStorage) SetIdAddr(id uint8) error {
	return ns.Storage.write(ns.id, id)
}

func (ns *NEStorage) ReadBuffer() ([]rune, error) {
	if res, err := ns.Storage.read(ns.buf, 32); err != nil {
		return nil, err
	} else {
		var res_ []rune = make([]rune, len(res.([]uint8)))
		for i := range res_ {

			res_[i] = rune(res.([]uint8)[i])
		}
		return res_, nil
	}
}

func (ns *NEStorage) GetDataById(id uint8) ([]rune, error) {
	//here we should set the flag on the other side to STATUS_REQUEST

	state_fp := ns.state

	{
		for {
			if state, err := ns.Storage.read(state_fp, 1); err != nil {
				return nil, err
			} else {
				if state.(uint8)&REQUEST != 0 {
					fmt.Printf("the source is bisy...\n")
					time.Sleep(time.Millisecond * 10)
				} else {
					break
				}
			}
		}
	}

	{
		new_state := REQUEST & TO_READ
		if err := ns.Storage.write(state_fp, new_state); err != nil {
			return nil, err
		}
	}

	if err := ns.SetIdAddr(id); err != nil {
		return nil, err
	}

	//here we should wait the flag on the other side to become STATUS_DONE
	{
		for {
			if state, err := ns.Storage.read(state_fp, 1); err != nil {
				return nil, err
			} else {
				if state.(uint8)|DONE_MASK != DONE_MASK {
					// fmt.Printf("waiting the task to be done... the state now is %b \n", state.(uint8))
					time.Sleep(time.Millisecond * 10)
				} else {
					break
				}
			}
		}
	}

	return ns.ReadBuffer()
}

func (ns *NEStorage) getfptr(lo, hi uint16) (*fatishPtr, error) {
	//TODO: alu: store state intead of polling mem
	if !ns.is_connected() {
		return nil, fmt.Errorf("not connected yet")
	}

	return &fatishPtr{
		//TODO read from nes.conf as well???
		Start: memaddr(uint16(ns.Storage.CpuBus.Read(lo)) + (uint16(ns.Storage.CpuBus.Read(hi)) << 8)),
	}, nil
}

func NewStorage() *NEStorage {
	s := &NEStorage{}

	s.connected = make(chan struct{})
	s.done = make(chan struct{})

	//TODO: to args
	s.start = 0x6000
	s.end = 0x6100

	s.Storage = Create()
	{
		sm := NewSharedMem(0xFF, int(s.end-s.start))
		s.Storage.CpuBus.Connect(s.start, s.end, sm)
	}

	return s
}
