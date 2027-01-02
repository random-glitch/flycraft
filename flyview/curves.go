package flyview

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	MaxEvolverCSVBytes      = 1 << 20
	MaxEvolverCSVRows       = 4096
	MaxEvolverCSVLabelBytes = 256
)

var evolverCSVHeader = [...]string{
	"generation",
	"selection_unseen_mean",
	"random_parent_unseen_mean",
	"selection_practice_mean",
	"random_parent_practice_mean",
	"selection_best",
	"random_parent_best",
}

var evolverScorePattern = regexp.MustCompile(`^[+-]?([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][+-]?[0-9]+)?$`)
var evolverGenerationPattern = regexp.MustCompile(`^[1-9][0-9]*$`)

type EvolverCurvePoint struct {
	Generation               uint64  `json:"generation"`
	SelectionUnseenMean      float64 `json:"selection_unseen_mean"`
	RandomParentUnseenMean   float64 `json:"random_parent_unseen_mean"`
	SelectionPracticeMean    float64 `json:"selection_practice_mean"`
	RandomParentPracticeMean float64 `json:"random_parent_practice_mean"`
	SelectionBest            string  `json:"selection_best"`
	RandomParentBest         string  `json:"random_parent_best"`
}

type EvolverCurveModel struct {
	mu     sync.RWMutex
	points []EvolverCurvePoint
}

func parseEvolverRecords(input []byte) ([][]string, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("flyview: Evolver CSV input is empty")
	}
	if len(input) > MaxEvolverCSVBytes {
		return nil, fmt.Errorf("flyview: Evolver CSV input exceeds %d bytes", MaxEvolverCSVBytes)
	}
	if !utf8.Valid(input) {
		return nil, fmt.Errorf("flyview: Evolver CSV input is not valid UTF-8")
	}
	const (
		fieldStart = iota
		unquotedField
		quotedField
		afterQuote
	)
	state := fieldStart
	records := make([][]string, 0)
	record := make([]string, 0, len(evolverCSVHeader))
	var field strings.Builder
	recordActive := false
	finishRecord := func() error {
		if !recordActive {
			return fmt.Errorf("flyview: blank CSV record")
		}
		record = append(record, field.String())
		field.Reset()
		if len(record) != len(evolverCSVHeader) {
			return fmt.Errorf("flyview: CSV record %d has %d columns, want %d", len(records)+1, len(record), len(evolverCSVHeader))
		}
		if len(records) >= MaxEvolverCSVRows+1 {
			return fmt.Errorf("flyview: Evolver CSV exceeds %d data rows", MaxEvolverCSVRows)
		}
		records = append(records, record)
		record = make([]string, 0, len(evolverCSVHeader))
		state = fieldStart
		recordActive = false
		return nil
	}
	for index := 0; index < len(input); {
		character := input[index]
		if state == quotedField {
			if character == '"' {
				if index+1 < len(input) && input[index+1] == '"' {
					field.WriteByte('"')
					index += 2
					continue
				}
				state = afterQuote
				index++
				continue
			}
			if character == '\r' && index+1 < len(input) && input[index+1] == '\n' {
				field.WriteByte('\r')
				field.WriteByte('\n')
				index += 2
				continue
			}
			field.WriteByte(character)
			index++
			continue
		}
		if character == '\r' {
			if index+1 >= len(input) || input[index+1] != '\n' {
				return nil, fmt.Errorf("flyview: bare carriage return in CSV")
			}
			if err := finishRecord(); err != nil {
				return nil, err
			}
			index += 2
			continue
		}
		if character == '\n' {
			if err := finishRecord(); err != nil {
				return nil, err
			}
			index++
			continue
		}
		switch state {
		case fieldStart:
			recordActive = true
			switch character {
			case ',':
				record = append(record, "")
				index++
			case '"':
				state = quotedField
				index++
			default:
				field.WriteByte(character)
				state = unquotedField
				index++
			}
		case unquotedField:
			switch character {
			case ',':
				record = append(record, field.String())
				field.Reset()
				state = fieldStart
				index++
			case '"':
				return nil, fmt.Errorf("flyview: quote in unquoted CSV field")
			default:
				field.WriteByte(character)
				index++
			}
		case afterQuote:
			switch character {
			case ',':
				record = append(record, field.String())
				field.Reset()
				state = fieldStart
				index++
			default:
				return nil, fmt.Errorf("flyview: unexpected character after quoted CSV field")
			}
		}
	}
	if state == quotedField {
		return nil, fmt.Errorf("flyview: unterminated quoted CSV field")
	}
	if recordActive {
		if err := finishRecord(); err != nil {
			return nil, err
		}
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("flyview: Evolver CSV has no records")
	}
	return records, nil
}

func parseEvolverGeneration(text string) (uint64, error) {
	if !evolverGenerationPattern.MatchString(text) {
		return 0, fmt.Errorf("flyview: invalid generation %q", text)
	}
	generation, err := strconv.ParseUint(text, 10, 64)
	if err != nil || generation == 0 || generation > MaxSafeInteger {
		return 0, fmt.Errorf("flyview: generation must be a positive JavaScript-safe integer")
	}
	return generation, nil
}

func parseEvolverScore(text string) (float64, error) {
	if !evolverScorePattern.MatchString(text) {
		return 0, fmt.Errorf("flyview: invalid score %q", text)
	}
	score, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(score) || math.IsInf(score, 0) {
		return 0, fmt.Errorf("flyview: score must be finite")
	}
	return score, nil
}

func validEvolverLabel(label string) bool {
	return len(label) <= MaxEvolverCSVLabelBytes && !strings.ContainsAny(label, "<>") && !strings.ContainsRune(label, '\x00')
}

func ParseEvolverCSV(input []byte) ([]EvolverCurvePoint, error) {
	records, err := parseEvolverRecords(input)
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("flyview: Evolver CSV requires at least one data row")
	}
	for index, expected := range evolverCSVHeader {
		if records[0][index] != expected {
			return nil, fmt.Errorf("flyview: malformed Evolver CSV header column %d", index+1)
		}
	}
	points := make([]EvolverCurvePoint, 0, len(records)-1)
	for index, record := range records[1:] {
		generation, err := parseEvolverGeneration(record[0])
		if err != nil {
			return nil, fmt.Errorf("flyview: data row %d: %w", index+1, err)
		}
		if generation != uint64(index+1) {
			return nil, fmt.Errorf("flyview: data row %d has generation %d, want %d", index+1, generation, index+1)
		}
		point := EvolverCurvePoint{Generation: generation}
		scores := []*float64{&point.SelectionUnseenMean, &point.RandomParentUnseenMean, &point.SelectionPracticeMean, &point.RandomParentPracticeMean}
		for column, destination := range scores {
			score, err := parseEvolverScore(record[column+1])
			if err != nil {
				return nil, fmt.Errorf("flyview: data row %d column %d: %w", index+1, column+2, err)
			}
			*destination = score
		}
		point.SelectionBest = record[5]
		point.RandomParentBest = record[6]
		if !validEvolverLabel(point.SelectionBest) || !validEvolverLabel(point.RandomParentBest) {
			return nil, fmt.Errorf("flyview: data row %d has an invalid best label", index+1)
		}
		points = append(points, point)
	}
	return points, nil
}

func cloneEvolverCurvePoints(input []EvolverCurvePoint) []EvolverCurvePoint {
	output := make([]EvolverCurvePoint, len(input))
	copy(output, input)
	return output
}

func (model *EvolverCurveModel) AcceptCSV(input []byte) error {
	points, err := ParseEvolverCSV(input)
	if err != nil {
		return err
	}
	model.mu.Lock()
	model.points = cloneEvolverCurvePoints(points)
	model.mu.Unlock()
	return nil
}

func (model *EvolverCurveModel) Points() []EvolverCurvePoint {
	model.mu.RLock()
	defer model.mu.RUnlock()
	return cloneEvolverCurvePoints(model.points)
}
