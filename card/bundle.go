package card

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type bundleData struct {
	n, nPlastic, rows      int
	csr, ddr, stim, stimHi []byte
	haveStimHi             bool
	pptr, pmeta, pw0, dan  []byte
}

func readCardFile(dir, name string, optional bool) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		if optional && errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return raw, nil
}

func readBundle(dir string) (bundleData, error) {
	var b bundleData
	var err error
	if b.csr, err = readCardFile(dir, "csr_ptr.bin", false); err != nil {
		return b, err
	}
	if b.ddr, err = readCardFile(dir, "ddr_edges.bin", false); err != nil {
		return b, err
	}
	if b.stim, err = readCardFile(dir, "stim_rows.bin", false); err != nil {
		return b, err
	}
	if b.stimHi, err = readCardFile(dir, "stim_rows_hi.bin", true); err != nil {
		return b, err
	}
	b.haveStimHi = b.stimHi != nil
	if b.pptr, err = readCardFile(dir, "pptr.bin", false); err != nil {
		return b, err
	}
	if b.pmeta, err = readCardFile(dir, "pmeta.bin", false); err != nil {
		return b, err
	}
	if b.pw0, err = readCardFile(dir, "pw0.bin", false); err != nil {
		return b, err
	}
	if b.dan, err = readCardFile(dir, "dan.bin", false); err != nil {
		return b, err
	}

	if len(b.csr) == 0 || len(b.csr)%4 != 0 {
		return b, fmt.Errorf("csr_ptr.bin: invalid size %d", len(b.csr))
	}
	b.n = len(b.csr) / 4
	if b.n > 1<<18 {
		return b, fmt.Errorf("csr_ptr.bin: %d neurons exceeds the card index width", b.n)
	}
	if len(b.pptr) != len(b.csr) {
		return b, fmt.Errorf("pptr.bin: size %d does not match csr_ptr.bin", len(b.pptr))
	}
	if len(b.ddr)%64 != 0 {
		return b, fmt.Errorf("ddr_edges.bin: size %d is not a whole number of beats", len(b.ddr))
	}
	if len(b.pmeta)%8 != 0 {
		return b, fmt.Errorf("pmeta.bin: size %d is not a whole number of links", len(b.pmeta))
	}
	b.nPlastic = len(b.pmeta) / 8
	if b.nPlastic > 0x7fff {
		return b, fmt.Errorf("pmeta.bin: %d links exceeds the card index width", b.nPlastic)
	}
	if len(b.pw0) != b.nPlastic*4 {
		return b, fmt.Errorf("pw0.bin: size %d does not match pmeta.bin", len(b.pw0))
	}
	if len(b.dan) != 12*4 {
		return b, fmt.Errorf("dan.bin: got %d bytes, want 48", len(b.dan))
	}
	b.rows = (b.n + 15) / 16
	if len(b.stim) != b.rows*8 {
		return b, fmt.Errorf("stim_rows.bin: size %d does not match neuron count", len(b.stim))
	}
	if b.haveStimHi && len(b.stimHi) != b.rows*4 {
		return b, fmt.Errorf("stim_rows_hi.bin: size %d does not match neuron count", len(b.stimHi))
	}

	nBeats := len(b.ddr) / 64
	for i := 0; i < b.n; i++ {
		ptr := binary.LittleEndian.Uint32(b.csr[i*4:])
		first, beats := uint64(ptr&0x3fffff), uint64(ptr>>22)
		if first+beats > uint64(nBeats) {
			return b, fmt.Errorf("csr_ptr.bin: row %d beat range is out of range", i)
		}
		pptr := binary.LittleEndian.Uint32(b.pptr[i*4:])
		base, count := uint64(pptr&0x7fff), uint64(pptr>>15)
		if base+count > uint64(b.nPlastic) {
			return b, fmt.Errorf("pptr.bin: row %d link range is out of range", i)
		}
	}
	for i := 0; i < b.nPlastic; i++ {
		meta := binary.LittleEndian.Uint64(b.pmeta[i*8:])
		for _, id := range []uint32{uint32(meta & 0x3ffff), uint32((meta >> 18) & 0x3ffff), uint32((meta >> 36) & 0x3ffff)} {
			if uint64(id) >= uint64(b.n) {
				return b, fmt.Errorf("pmeta.bin: link %d has an out-of-range neuron index", i)
			}
		}
	}
	for i := 0; i < 12; i++ {
		if id := binary.LittleEndian.Uint32(b.dan[i*4:]); uint64(id) >= uint64(b.n) {
			return b, fmt.Errorf("dan.bin: neuron %d is out of range", id)
		}
	}
	return b, nil
}

// LoadBundle loads wiring, stimulus, and plastic tables through BAR0 and DDR3.
// It does not write flash and does not implicitly start a new life.
func (c *Card) LoadBundle(dir string) error {
	b, err := readBundle(dir)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	c.bar.Write32(regNeurons, uint32(b.n))
	c.bar.Write32(regDDRPtr, 0)
	for off := 0; off < len(b.ddr); off += 64 {
		for lane := 0; lane < 16; lane++ {
			word := binary.LittleEndian.Uint32(b.ddr[off+lane*4:])
			c.bar.Write32(regDDRWriteBuf+uint32(lane*4), word)
		}
	}
	if err := c.waitDDRLocked(60 * time.Second); err != nil {
		return fmt.Errorf("loading DDR wiring: %w", err)
	}

	c.bar.Write32(regCSRAddr, 0)
	for off := 0; off < len(b.csr); off += 4 {
		c.bar.Write32(regCSRData, binary.LittleEndian.Uint32(b.csr[off:]))
	}

	mode := uint32(0)
	if b.haveStimHi {
		mode = 1
	}
	c.bar.Write32(regStimMode, mode)
	c.bar.Write32(regStimAddr, 0)
	for row := 0; row < b.rows; row++ {
		c.bar.Write32(regStimLo, binary.LittleEndian.Uint32(b.stim[row*8:]))
		c.bar.Write32(regStimHi, binary.LittleEndian.Uint32(b.stim[row*8+4:]))
		if mode != 0 {
			c.bar.Write32(regStimHi2, binary.LittleEndian.Uint32(b.stimHi[row*4:]))
		}
	}

	c.bar.Write32(regPPTRAddr, 0)
	for off := 0; off < len(b.pptr); off += 4 {
		c.bar.Write32(regPPTRData, binary.LittleEndian.Uint32(b.pptr[off:]))
	}
	c.bar.Write32(regPMetaAddr, 0)
	for off := 0; off < len(b.pmeta); off += 8 {
		meta := binary.LittleEndian.Uint64(b.pmeta[off:])
		c.bar.Write32(regPMetaLo, uint32(meta))
		c.bar.Write32(regPMetaHi, uint32(meta>>32))
	}
	c.bar.Write32(regPW0Addr, 0)
	for off := 0; off < len(b.pw0); off += 4 {
		c.bar.Write32(regPW0Data, binary.LittleEndian.Uint32(b.pw0[off:]))
	}
	c.bar.Write32(regDANAddr, 0)
	for off := 0; off < len(b.dan); off += 4 {
		c.bar.Write32(regDANData, binary.LittleEndian.Uint32(b.dan[off:]))
	}
	c.bar.Write32(regNPlastic, uint32(b.nPlastic))
	c.bar.Write32(regKDep, uint32(c.kDep))
	c.bar.Write32(regLam, uint32(c.lam))

	c.n, c.nPlastic = b.n, b.nPlastic
	c.stim32 = mode != 0
	c.loaded = true
	return nil
}
