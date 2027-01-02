package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"

	"github.com/random-glitch/flycraft/gpu"
)

type smallFixture struct {
	n            int
	csrRaw       []byte
	ddrRaw       []byte
	stimRaw      []byte
	stimHiRaw    []byte
	danRaw       []byte
	pptrRaw      []byte
	pmetaRaw     []byte
	pw0Raw       []byte
	csr          []uint32
	links        []gpu.Link
	plasticLinks int
	plasticStart []uint32
	plasticEnd   []uint32
	plastic      []gpu.PlasticLink
	dan          []uint32
}

func readSmallFixture(dir string) (*smallFixture, error) {
	read := func(name string, required bool) ([]byte, error) {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			if !required && os.IsNotExist(err) {
				return nil, nil
			}
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		return raw, nil
	}
	f := &smallFixture{}
	var err error
	if f.csrRaw, err = read("csr_ptr.bin", true); err != nil {
		return nil, err
	}
	if f.ddrRaw, err = read("ddr_edges.bin", true); err != nil {
		return nil, err
	}
	if f.stimRaw, err = read("stim_rows.bin", true); err != nil {
		return nil, err
	}
	if f.stimHiRaw, err = read("stim_rows_hi.bin", false); err != nil {
		return nil, err
	}
	if f.pptrRaw, err = read("pptr.bin", true); err != nil {
		return nil, err
	}
	if f.pmetaRaw, err = read("pmeta.bin", true); err != nil {
		return nil, err
	}
	if f.pw0Raw, err = read("pw0.bin", true); err != nil {
		return nil, err
	}
	if f.danRaw, err = read("dan.bin", true); err != nil {
		return nil, err
	}
	if len(f.csrRaw) == 0 || len(f.csrRaw)%4 != 0 || len(f.pptrRaw) != len(f.csrRaw) {
		return nil, fmt.Errorf("invalid CSR or plastic pointer size")
	}
	if len(f.ddrRaw)%64 != 0 || len(f.pmetaRaw)%8 != 0 || len(f.pw0Raw) != len(f.pmetaRaw)/2 || len(f.danRaw) != 48 {
		return nil, fmt.Errorf("invalid fixture table size")
	}
	f.n = len(f.csrRaw) / 4
	rows := (f.n + 15) / 16
	if len(f.stimRaw) != rows*8 || len(f.stimHiRaw) != 0 && len(f.stimHiRaw) != rows*4 {
		return nil, fmt.Errorf("stimulus row size mismatch")
	}
	nBeats := len(f.ddrRaw) / 64
	for off := 0; off < len(f.ddrRaw); off += 4 {
		word := binary.LittleEndian.Uint32(f.ddrRaw[off:])
		if word&(uint32(1)<<31) != 0 && uint64(word&0x3FFFF) >= uint64(f.n) {
			return nil, fmt.Errorf("fixture target out of range")
		}
	}
	f.csr = make([]uint32, f.n+1)
	for i := 0; i < f.n; i++ {
		f.csr[i] = uint32(len(f.links))
		ptr := binary.LittleEndian.Uint32(f.csrRaw[i*4:])
		first := uint64(ptr & 0x3FFFFF)
		beats := uint64(ptr >> 22)
		if first+beats > uint64(nBeats) {
			return nil, fmt.Errorf("fixture CSR row out of range")
		}
		for beat := uint64(0); beat < beats; beat++ {
			base := int((first + beat) * 16)
			for lane := 0; lane < 16; lane++ {
				word := binary.LittleEndian.Uint32(f.ddrRaw[(base+lane)*4:])
				if word&(uint32(1)<<31) == 0 {
					continue
				}
				weight := int32((word >> 18) & 0x1FFF)
				if weight >= 1<<12 {
					weight -= 1 << 13
				}
				f.links = append(f.links, gpu.Link{Target: word & 0x3FFFF, Weight: weight})
			}
		}
	}
	f.csr[f.n] = uint32(len(f.links))
	plasticCount := len(f.pmetaRaw) / 8
	f.plasticStart = make([]uint32, f.n)
	f.plasticEnd = make([]uint32, f.n)
	for i := 0; i < f.n; i++ {
		ptr := binary.LittleEndian.Uint32(f.pptrRaw[i*4:])
		base := uint64(ptr & 0x7FFF)
		count := uint64(ptr >> 15)
		if base+count > uint64(plasticCount) {
			return nil, fmt.Errorf("fixture plastic row out of range")
		}
		f.plasticStart[i] = uint32(base)
		f.plasticEnd[i] = uint32(base + count)
	}
	f.plastic = make([]gpu.PlasticLink, 0, plasticCount)
	for i := 0; i < plasticCount; i++ {
		meta := binary.LittleEndian.Uint64(f.pmetaRaw[i*8:])
		for _, id := range []uint64{meta & 0x3FFFF, (meta >> 18) & 0x3FFFF, (meta >> 36) & 0x3FFFF} {
			if id >= uint64(f.n) {
				return nil, fmt.Errorf("fixture plastic neuron out of range")
			}
		}
		w0 := binary.LittleEndian.Uint32(f.pw0Raw[i*4:])
		if w0 > 0x7FFFFFFF {
			return nil, fmt.Errorf("fixture plastic weight out of range")
		}
		f.plastic = append(f.plastic, gpu.PlasticLink{
			Target:        uint32(meta & 0x3FFFF),
			Memory:        uint32((meta >> 18) & 0x3FFFF),
			Shuffled:      uint32((meta >> 36) & 0x3FFFF),
			InitialWeight: int64(w0),
			Weight:        int64(w0),
			Negative:      meta&(uint64(1)<<54) != 0,
			Approach:      meta&(uint64(1)<<55) != 0,
		})
	}
	f.plasticLinks = plasticCount
	f.dan = make([]uint32, 12)
	for i := 0; i < 12; i++ {
		f.dan[i] = binary.LittleEndian.Uint32(f.danRaw[i*4:])
		if uint64(f.dan[i]) >= uint64(f.n) {
			return nil, fmt.Errorf("fixture punishment neuron out of range")
		}
	}
	for i := 0; i < f.n; i++ {
		row, lane := i/16, i%16
		word := binary.LittleEndian.Uint32(f.stimRaw[(row*2+lane/8)*4:])
		group := (word >> uint((lane%8)*3)) & 7
		if len(f.stimHiRaw) != 0 {
			hi := binary.LittleEndian.Uint32(f.stimHiRaw[row*4:])
			group |= ((hi >> uint(lane*2)) & 3) << 3
		}
		if group >= gpu.Groups {
			return nil, fmt.Errorf("fixture group out of range")
		}
	}
	return f, nil
}

func (f *smallFixture) catalogueGroups(catalogue [][]uint32, rates [gpu.Groups]uint32) ([]uint8, error) {
	if len(catalogue) != gpu.Groups || len(catalogue[0]) != 0 || rates[0] != 0 {
		return nil, fmt.Errorf("input group zero must be empty with rate zero")
	}
	used := make([]bool, f.n)
	for group, cells := range catalogue {
		if len(cells) != 0 && rates[group] == 0 {
			return nil, fmt.Errorf("listed input group %d has zero rate", group)
		}
		for _, id := range cells {
			if uint64(id) >= uint64(f.n) || used[id] {
				return nil, fmt.Errorf("invalid or duplicate input cell")
			}
			used[id] = true
		}
	}
	return groupsFromCatalogue(f.n, catalogue), nil
}

func (f *smallFixture) ordinaryGraph(catalogue [][]uint32, rates [gpu.Groups]uint32) (*gpu.Graph, error) {
	groups, err := f.catalogueGroups(catalogue, rates)
	if err != nil {
		return nil, err
	}
	return gpu.NewGraph(f.n, f.csr, f.links, groups, rates)
}

func (f *smallFixture) plasticGraph(catalogue [][]uint32, rates [gpu.Groups]uint32) (*gpu.Graph, error) {
	groups, err := f.catalogueGroups(catalogue, rates)
	if err != nil {
		return nil, err
	}
	if len(f.plastic) == 0 || len(f.plasticStart) != f.n || len(f.plasticEnd) != f.n {
		return nil, fmt.Errorf("fixture has no complete plastic table")
	}
	return gpu.NewPlasticGraph(f.n, f.csr, f.links, f.plasticStart, f.plasticEnd, f.plastic, f.dan, groups, rates)
}

func (f *smallFixture) writeOrdinaryView(dir string) error {
	files := map[string][]byte{
		"csr_ptr.bin":   f.csrRaw,
		"ddr_edges.bin": f.ddrRaw,
		"stim_rows.bin": f.stimRaw,
		"dan.bin":       f.danRaw,
		"pptr.bin":      make([]byte, len(f.csrRaw)),
		"pmeta.bin":     {},
		"pw0.bin":       {},
	}
	if len(f.stimHiRaw) != 0 {
		files["stim_rows_hi.bin"] = f.stimHiRaw
	}
	for name, raw := range files {
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
			return err
		}
	}
	return nil
}
