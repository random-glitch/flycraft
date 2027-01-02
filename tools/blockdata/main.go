// Command blockdata regenerates player/blockdata.json.gz from the pinned
// PrismarineJS minecraft-data files. It records, for every block state,
// the hardness and which tool is fast on it, plus the item IDs that can
// harvest it, and for every tool item its dig speed. The player package
// embeds the result; nothing else in the tree reads these files.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	baseURL  = "https://raw.githubusercontent.com/PrismarineJS/minecraft-data/0472b895985a7be903a86dfd8ce814c1edb8d8d2/data/pc/1.21.1/"
	blockSHA = "7d1d95c4e0255f9f269293e8077c7923c9ec0ff902a9a475ed131da8b26bc654"
	itemSHA  = "f0960c81bbd2b10f9ab6187c567dec4f88fee7893d7b119423045abb635631f6"
)

type blockStateJSON struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	NumValues int      `json:"num_values"`
	Values    []string `json:"values,omitempty"`
}

type blockJSON struct {
	Name         string           `json:"name"`
	MinStateID   int              `json:"minStateId"`
	MaxStateID   int              `json:"maxStateId"`
	Hardness     float64          `json:"hardness"`
	Material     string           `json:"material"`
	HarvestTools map[string]bool  `json:"harvestTools"`
	States       []blockStateJSON `json:"states"`
}

type itemJSON struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	StackSize int    `json:"stackSize"`
}

// output is what the player package reads back. One entry per block; the
// player package expands min..max into a per-state table.
type blockEntry struct {
	Name     string           `json:"name"`
	Min      int              `json:"min"`
	Max      int              `json:"max"`
	Hardness float32          `json:"hardness"`
	Category string           `json:"category"` // pickaxe, axe, shovel, hoe, or ""
	Harvest  []int32          `json:"harvest"`  // item IDs that harvest it; empty = any tool
	States   []blockStateJSON `json:"states,omitempty"`
}

type itemEntry struct {
	ID        int32   `json:"id"`
	Name      string  `json:"name"`
	Category  string  `json:"category"` // pickaxe, axe, shovel, hoe, sword, shears, or ""
	Speed     float32 `json:"speed"`    // dig speed when effective; 0 = not a tool
	StackSize int     `json:"stackSize"`
}

type output struct {
	Blocks []blockEntry `json:"blocks"`
	Items  []itemEntry  `json:"items"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "blockdata:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: blockdata [output.gz]")
	}
	blockData, err := download("blocks.json", blockSHA)
	if err != nil {
		return err
	}
	itemData, err := download("items.json", itemSHA)
	if err != nil {
		return err
	}
	var blocks []blockJSON
	if err := json.Unmarshal(blockData, &blocks); err != nil {
		return fmt.Errorf("parse blocks.json: %w", err)
	}
	var items []itemJSON
	if err := json.Unmarshal(itemData, &items); err != nil {
		return fmt.Errorf("parse items.json: %w", err)
	}

	out := output{Blocks: make([]blockEntry, 0, len(blocks)), Items: make([]itemEntry, 0, len(items))}
	stateCount := 0
	for _, b := range blocks {
		if b.MinStateID != stateCount || b.MaxStateID < b.MinStateID {
			return fmt.Errorf("%s has non-contiguous state range %d..%d", b.Name, b.MinStateID, b.MaxStateID)
		}
		stateCount = b.MaxStateID + 1
		entry := blockEntry{
			Name:     strings.TrimPrefix(b.Name, "minecraft:"),
			Min:      b.MinStateID,
			Max:      b.MaxStateID,
			Hardness: float32(b.Hardness),
			Category: materialCategory(b.Material),
			States:   b.States,
		}

		for id := range b.HarvestTools {
			n, err := strconv.ParseInt(id, 10, 32)
			if err != nil {
				return fmt.Errorf("%s harvest tool %q is not an item id", b.Name, id)
			}
			entry.Harvest = append(entry.Harvest, int32(n))
		}
		sort.Slice(entry.Harvest, func(i, j int) bool { return entry.Harvest[i] < entry.Harvest[j] })
		out.Blocks = append(out.Blocks, entry)
	}
	for _, it := range items {
		category, speed := toolFor(it.Name)
		out.Items = append(out.Items, itemEntry{
			ID: int32(it.ID), Name: strings.TrimPrefix(it.Name, "minecraft:"),
			Category: category, Speed: speed, StackSize: it.StackSize,
		})
	}
	sort.Slice(out.Items, func(i, j int) bool { return out.Items[i].ID < out.Items[j].ID })

	data, err := json.Marshal(out)
	if err != nil {
		return fmt.Errorf("encode output: %w", err)
	}
	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	zw.Header.ModTime = time.Time{}
	zw.Header.OS = 255
	if _, err := zw.Write(data); err != nil {
		return fmt.Errorf("compress output: %w", err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("compress output: %w", err)
	}
	output := defaultOutput()
	if len(os.Args) == 2 {
		output = os.Args[1]
	}
	if err := os.WriteFile(output, compressed.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", output, err)
	}
	return nil
}

func download(name, wantSHA string) ([]byte, error) {
	client := http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(baseURL + name)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", name, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	sum := sha256.Sum256(data)
	if gotSHA := hex.EncodeToString(sum[:]); gotSHA != wantSHA {
		return nil, fmt.Errorf("%s SHA-256 is %s, want %s", name, gotSHA, wantSHA)
	}
	return data, nil
}

func defaultOutput() string {
	dir, err := os.Getwd()
	if err == nil {
		for {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				return filepath.Join(dir, "player", "blockdata.json.gz")
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return filepath.Join("player", "blockdata.json.gz")
}

// materialCategory reads the effective tool category out of a block's
// material string. Materials are semicolon-separated tags; the mineable/*
// one names the tool that is fast on the block. Ores a wooden tool cannot
// harvest still take a pickaxe.
func materialCategory(material string) string {
	for _, part := range strings.Split(material, ";") {
		if category, ok := strings.CutPrefix(part, "mineable/"); ok {
			switch category {
			case "pickaxe", "axe", "shovel", "hoe":
				return category
			}
		}
	}
	if material == "incorrect_for_wooden_tool" {
		return "pickaxe"
	}
	return ""
}

// toolFor gives the category and dig speed of a tool item by name. The
// speeds are the vanilla constants for each material and tool kind.
func toolFor(name string) (string, float32) {
	var kind, material string
	switch {
	case strings.HasSuffix(name, "_pickaxe"):
		kind = "pickaxe"
	case strings.HasSuffix(name, "_axe"):
		kind = "axe"
	case strings.HasSuffix(name, "_shovel"):
		kind = "shovel"
	case strings.HasSuffix(name, "_hoe"):
		kind = "hoe"
	case strings.HasSuffix(name, "_sword"):
		kind = "sword"
	case name == "shears":
		return "shears", 2.0
	case name == "flint_and_steel":
		return "", 1.0
	case name == "brush":
		return "", 1.0
	default:
		return "", 0
	}
	for _, prefix := range []string{"wooden_", "stone_", "iron_", "golden_", "diamond_", "netherite_"} {
		if strings.HasPrefix(name, prefix) {
			material = strings.TrimSuffix(prefix, "_")
			break
		}
	}
	if material == "" {
		return "", 0
	}
	speeds := map[string]map[string]float32{
		"pickaxe": {"wooden": 2.0, "stone": 4.0, "iron": 6.0, "golden": 12.0, "diamond": 8.0, "netherite": 9.0},
		"axe":     {"wooden": 2.0, "stone": 4.0, "iron": 6.0, "golden": 12.0, "diamond": 8.0, "netherite": 9.0},
		"shovel":  {"wooden": 2.0, "stone": 3.0, "iron": 4.0, "golden": 12.0, "diamond": 5.0, "netherite": 6.0},
		"hoe":     {"wooden": 2.0, "stone": 3.0, "iron": 4.0, "golden": 12.0, "diamond": 5.0, "netherite": 6.0},
		"sword":   {"wooden": 4.0, "stone": 4.0, "iron": 4.0, "golden": 4.0, "diamond": 4.0, "netherite": 4.0},
	}
	speed, ok := speeds[kind][material]
	if !ok {
		return "", 0
	}
	return kind, float32(speed)
}
