//go:build linux

package card

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	barBytes      = 256 * 1024
	flyBrainSysID = 0xfb030001
)

type mappedBAR struct {
	file *os.File
	data []byte
}

func (b *mappedBAR) Read32(offset uint32) uint32 {
	if uint64(offset)+4 > uint64(len(b.data)) {
		return 0
	}
	p := (*uint32)(unsafe.Pointer(&b.data[offset]))
	// PCIe BAR writes must not use locked atomic instructions: some FPGA
	// endpoints do not acknowledge them. Card methods serialize BAR access.
	return *p
}

func (b *mappedBAR) Write32(offset, value uint32) {
	if uint64(offset)+4 > uint64(len(b.data)) {
		return
	}
	p := (*uint32)(unsafe.Pointer(&b.data[offset]))
	*p = value
}

func (b *mappedBAR) Close() error {
	var err error
	if b.data != nil {
		err = syscall.Munmap(b.data)
		b.data = nil
	}
	if b.file != nil {
		if closeErr := b.file.Close(); err == nil {
			err = closeErr
		}
		b.file = nil
	}
	return err
}

func openBAR(path string) (*mappedBAR, error) {
	f, err := os.OpenFile(path, os.O_RDWR|syscall.O_SYNC, 0)
	if err != nil {
		return nil, err
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, barBytes, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &mappedBAR{file: f, data: data}, nil
}

func openResource(resource string) (*Card, error) {
	if resource != "" {
		bar, err := openBAR(resource)
		if err != nil {
			return nil, fmt.Errorf("open PCIe BAR0 %s: %w", resource, err)
		}
		c := newCard(bar, bar.Close)
		c.refreshConfig()
		if id := bar.Read32(regSysID); id != 0 && id != flyBrainSysID {
			_ = bar.Close()
			return nil, fmt.Errorf("PCIe BAR0 %s has SYSID 0x%08x, want 0x%08x (load the chip image separately)", resource, id, flyBrainSysID)
		}
		return c, nil
	}
	return discoverBAR()
}

func discoverBAR() (*Card, error) {
	paths, err := filepath.Glob("/sys/bus/pci/devices/*/resource0")
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, path := range paths {
		bar, openErr := openBAR(path)
		if openErr != nil {
			lastErr = openErr
			continue
		}
		id := bar.Read32(regSysID)
		if id == flyBrainSysID {
			c := newCard(bar, bar.Close)
			c.refreshConfig()
			return c, nil
		}
		_ = bar.Close()
		if id != 0 {
			lastErr = fmt.Errorf("%s is not a fly-brain BAR (SYSID 0x%08x)", path, id)
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("no fly-brain PCIe BAR found: %w; pass an explicit resource and load the chip image separately", lastErr)
	}
	return nil, fmt.Errorf("no fly-brain PCIe BAR found; pass an explicit resource and load the chip image separately")
}
