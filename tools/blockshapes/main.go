// Command blockshapes regenerates world/shapes.json.gz from the pinned
// PrismarineJS minecraft-data files.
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
	baseURL = "https://raw.githubusercontent.com/PrismarineJS/minecraft-data/0472b895985a7be903a86dfd8ce814c1edb8d8d2/data/pc/"

	shapeFile = "1.20.5/blockCollisionShapes.json"
	shapeSHA  = "fac384f740f14ab24b7c422a30a5fbb742e715433a07cae726ef8f9bfbde8036"
	blockFile = "1.21.1/blocks.json"
	blockSHA  = "7d1d95c4e0255f9f269293e8077c7923c9ec0ff902a9a475ed131da8b26bc654"
)

type shapeJSON struct {
	Blocks map[string]json.RawMessage `json:"blocks"`
	Shapes map[string][][6]float64    `json:"shapes"`
}

type blockJSON struct {
	Name       string `json:"name"`
	MinStateID int    `json:"minStateId"`
	MaxStateID int    `json:"maxStateId"`
}

type outputJSON struct {
	Shapes      [][][6]float64 `json:"shapes"`
	StateShapes []int          `json:"stateShapes"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "blockshapes:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: blockshapes [output.gz]")
	}
	shapeData, err := download(shapeFile, shapeSHA)
	if err != nil {
		return err
	}
	blockData, err := download(blockFile, blockSHA)
	if err != nil {
		return err
	}
	var shapes shapeJSON
	if err := json.Unmarshal(shapeData, &shapes); err != nil {
		return fmt.Errorf("parse %s: %w", shapeFile, err)
	}
	var blocks []blockJSON
	if err := json.Unmarshal(blockData, &blocks); err != nil {
		return fmt.Errorf("parse %s: %w", blockFile, err)
	}

	stateCount := 0
	for _, b := range blocks {
		if b.MinStateID != stateCount || b.MaxStateID < b.MinStateID {
			return fmt.Errorf("%s has non-contiguous state range %d..%d", b.Name, b.MinStateID, b.MaxStateID)
		}
		stateCount = b.MaxStateID + 1
	}
	stateShapes := make([]int, stateCount)
	for i := range stateShapes {
		stateShapes[i] = -1
	}
	distinct := make([][][6]float64, 0)
	byNumber := make(map[int]int)
	byGeometry := make(map[string]int)
	for _, b := range blocks {
		name := strings.TrimPrefix(b.Name, "minecraft:")
		raw, ok := shapes.Blocks[name]
		if !ok {
			return fmt.Errorf("no collision shape entry for %s", b.Name)
		}
		count := b.MaxStateID - b.MinStateID + 1
		var numbers []int
		if len(raw) != 0 && raw[0] == '[' {
			if err := json.Unmarshal(raw, &numbers); err != nil {
				return fmt.Errorf("parse shape list for %s: %w", b.Name, err)
			}
			if len(numbers) != count {
				return fmt.Errorf("%s has %d shape entries for %d states", b.Name, len(numbers), count)
			}
		} else {
			var number int
			if err := json.Unmarshal(raw, &number); err != nil {
				return fmt.Errorf("parse shape number for %s: %w", b.Name, err)
			}
			numbers = make([]int, count)
			for i := range numbers {
				numbers[i] = number
			}
		}
		for offset, number := range numbers {
			index, ok := byNumber[number]
			if !ok {
				boxes, ok := shapes.Shapes[strconv.Itoa(number)]
				if !ok {
					return fmt.Errorf("%s refers to missing shape %d", b.Name, number)
				}
				key, err := geometryKey(boxes)
				if err != nil {
					return fmt.Errorf("encode shape %d: %w", number, err)
				}
				if existing, ok := byGeometry[key]; ok {
					index = existing
				} else {
					index = len(distinct)
					distinct = append(distinct, cloneBoxes(boxes))
					byGeometry[key] = index
				}
				byNumber[number] = index
			}
			state := b.MinStateID + offset
			if state < 0 || state >= len(stateShapes) {
				return fmt.Errorf("%s state %d is out of range", b.Name, state)
			}
			stateShapes[state] = index
		}
	}
	for state, index := range stateShapes {
		if index < 0 {
			return fmt.Errorf("state %d has no collision shape", state)
		}
	}

	data, err := json.Marshal(outputJSON{Shapes: distinct, StateShapes: stateShapes})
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
	gotSHA := hex.EncodeToString(sum[:])
	if gotSHA != wantSHA {
		return nil, fmt.Errorf("%s SHA-256 is %s, want %s", name, gotSHA, wantSHA)
	}
	return data, nil
}

func geometryKey(boxes [][6]float64) (string, error) {
	ordered := cloneBoxes(boxes)
	sort.Slice(ordered, func(i, j int) bool {
		for axis := range 3 {
			if ordered[i][axis] != ordered[j][axis] {
				return ordered[i][axis] < ordered[j][axis]
			}
			if ordered[i][axis+3] != ordered[j][axis+3] {
				return ordered[i][axis+3] < ordered[j][axis+3]
			}
		}
		return false
	})
	data, err := json.Marshal(ordered)
	return string(data), err
}

func cloneBoxes(boxes [][6]float64) [][6]float64 {
	if len(boxes) == 0 {
		return make([][6]float64, 0)
	}
	return append([][6]float64(nil), boxes...)
}

func defaultOutput() string {
	dir, err := os.Getwd()
	if err == nil {
		for {
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				return filepath.Join(dir, "world", "shapes.json.gz")
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return filepath.Join("world", "shapes.json.gz")
}
