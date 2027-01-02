package evolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

var winnerExportFields = []string{"version", "arms"}
var winnerArmFields = []string{"arm", "generations"}
var winnerGenerationFields = []string{"generation", "best"}
var winnerBestFields = []string{"genome", "parent_label", "mutation_log", "practice_mean", "unseen_mean", "practice_outcomes", "unseen_outcomes"}
var winnerGenomeFields = []string{"label", "appetite", "learning", "forgetting_recovery", "reward_category", "reward_magnitude", "growth_probability", "growth_rate", "grown_links", "boundary", "valid", "invalid_reason"}
var winnerGrownLinkFields = []string{"link_id", "source", "destination", "strength"}
var winnerBoundaryFields = []string{"original_wiring", "body_identity", "added_neurons", "present_neurons", "max_added_neurons", "lifetime_new_links", "present_new_links", "firing_stop_disabled"}
var winnerMutationFields = []string{"field", "link_id", "before", "after", "delta", "applied_delta", "category_before", "category_after", "before_int", "after_int", "int_delta", "applied_int_delta"}
var winnerOutcomeFields = []string{"total", "completed", "failed", "cut"}

func winnerFieldAllowed(fields []string, name string) bool {
	for _, field := range fields {
		if field == name {
			return true
		}
	}
	return false
}

func winnerStrictObject(data []byte, fields []string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delimiter, ok := token.(json.Delim)
	if !ok || delimiter != '{' {
		return nil, fmt.Errorf("expected JSON object")
	}
	object := make(map[string]json.RawMessage, len(fields))
	for decoder.More() {
		token, err = decoder.Token()
		if err != nil {
			return nil, err
		}
		name, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("object key is not a string")
		}
		if !winnerFieldAllowed(fields, name) {
			return nil, fmt.Errorf("unknown field %q", name)
		}
		if _, exists := object[name]; exists {
			return nil, fmt.Errorf("duplicate field %q", name)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return nil, fmt.Errorf("field %q is null", name)
		}
		object[name] = value
	}
	token, err = decoder.Token()
	if err != nil {
		return nil, err
	}
	if delimiter, ok = token.(json.Delim); !ok || delimiter != '}' {
		return nil, fmt.Errorf("unterminated JSON object")
	}
	if decoder.InputOffset() != int64(len(data)) {
		return nil, fmt.Errorf("trailing data in object")
	}
	for _, field := range fields {
		if _, exists := object[field]; !exists {
			return nil, fmt.Errorf("missing field %q", field)
		}
	}
	return object, nil
}

func winnerDecodeTyped(data []byte, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if decoder.InputOffset() != int64(len(data)) {
		return fmt.Errorf("trailing data")
	}
	return nil
}

func (value *WinnerExport) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerExportFields); err != nil {
		return err
	}
	type plain WinnerExport
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerExport(decoded)
	return nil
}

func (value *WinnerArm) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerArmFields); err != nil {
		return err
	}
	type plain WinnerArm
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerArm(decoded)
	return nil
}

func (value *WinnerGeneration) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerGenerationFields); err != nil {
		return err
	}
	type plain WinnerGeneration
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerGeneration(decoded)
	return nil
}

func (value *WinnerBest) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerBestFields); err != nil {
		return err
	}
	type plain WinnerBest
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerBest(decoded)
	return nil
}

func (value *WinnerGenome) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerGenomeFields); err != nil {
		return err
	}
	type plain WinnerGenome
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerGenome(decoded)
	return nil
}

func (value *WinnerGrownLink) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerGrownLinkFields); err != nil {
		return err
	}
	type plain WinnerGrownLink
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerGrownLink(decoded)
	return nil
}

func (value *WinnerBoundary) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerBoundaryFields); err != nil {
		return err
	}
	type plain WinnerBoundary
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerBoundary(decoded)
	return nil
}

func (value *WinnerMutationEvent) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerMutationFields); err != nil {
		return err
	}
	type plain WinnerMutationEvent
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerMutationEvent(decoded)
	return nil
}

func (value *WinnerOutcomeCounts) UnmarshalJSON(data []byte) error {
	if _, err := winnerStrictObject(data, winnerOutcomeFields); err != nil {
		return err
	}
	type plain WinnerOutcomeCounts
	var decoded plain
	if err := winnerDecodeTyped(data, &decoded); err != nil {
		return err
	}
	*value = WinnerOutcomeCounts(decoded)
	return nil
}

func ParseWinnerJSON(input []byte) (*WinnerExport, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("winner JSON is empty")
	}
	if len(input) > MaxWinnerJSONBytes {
		return nil, fmt.Errorf("winner JSON exceeds %d bytes", MaxWinnerJSONBytes)
	}
	if !utf8.Valid(input) {
		return nil, fmt.Errorf("winner JSON is not valid UTF-8")
	}
	if err := validateWinnerJSONStrings(input); err != nil {
		return nil, fmt.Errorf("invalid winner JSON: %w", err)
	}
	if err := validateWinnerJSONNumbers(input); err != nil {
		return nil, fmt.Errorf("invalid winner JSON: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(input))
	var export WinnerExport
	if err := decoder.Decode(&export); err != nil {
		return nil, fmt.Errorf("invalid winner JSON: %w", err)
	}
	if decoder.InputOffset() != int64(len(input)) {
		return nil, fmt.Errorf("winner JSON has trailing data")
	}
	if err := validateWinnerExport(&export); err != nil {
		return nil, err
	}
	return &export, nil
}

func validateWinnerExport(export *WinnerExport) error {
	if export == nil {
		return fmt.Errorf("winner export is nil")
	}
	if export.Version != WinnerJSONVersion {
		return fmt.Errorf("winner JSON version %d is unsupported", export.Version)
	}
	if len(export.Arms) != 2 {
		return fmt.Errorf("winner export requires exactly two arms")
	}
	if export.Arms[0].Arm != WinnerArmSelection || export.Arms[1].Arm != WinnerArmRandomParents {
		return fmt.Errorf("winner arms are missing, duplicated, or misidentified")
	}
	if len(export.Arms[0].Generations) != len(export.Arms[1].Generations) {
		return fmt.Errorf("arms have misaligned generation counts")
	}
	if len(export.Arms[0].Generations) > MaxWinnerRows {
		return fmt.Errorf("winner export exceeds %d rows per arm", MaxWinnerRows)
	}
	previous := 0
	for index := range export.Arms[0].Generations {
		selection := export.Arms[0].Generations[index]
		random := export.Arms[1].Generations[index]
		if selection.Generation <= 0 || random.Generation <= 0 || selection.Generation != random.Generation || (index > 0 && selection.Generation <= previous) {
			return fmt.Errorf("duplicate, non-increasing, or misaligned generation at row %d", index+1)
		}
		previous = selection.Generation
		for _, arm := range export.Arms {
			if err := validateWinnerBest(arm.Generations[index].Best); err != nil {
				return fmt.Errorf("arm %s generation %d: %w", arm.Arm, index+1, err)
			}
		}
	}
	return nil
}

func winnerHex4(data []byte) (uint16, bool) {
	if len(data) != 4 {
		return 0, false
	}
	var value uint16
	for _, character := range data {
		value <<= 4
		switch {
		case character >= '0' && character <= '9':
			value += uint16(character - '0')
		case character >= 'a' && character <= 'f':
			value += uint16(character-'a') + 10
		case character >= 'A' && character <= 'F':
			value += uint16(character-'A') + 10
		default:
			return 0, false
		}
	}
	return value, true
}

func validateWinnerJSONStrings(input []byte) error {
	inString := false
	for index := 0; index < len(input); {
		if !inString {
			if input[index] == '"' {
				inString = true
			}
			index++
			continue
		}
		switch input[index] {
		case '"':
			inString = false
			index++
		case '\\':
			if index+1 >= len(input) {
				return fmt.Errorf("unterminated winner JSON escape")
			}
			if input[index+1] != 'u' {
				index += 2
				continue
			}
			if index+6 > len(input) {
				return fmt.Errorf("short winner JSON Unicode escape")
			}
			first, ok := winnerHex4(input[index+2 : index+6])
			if !ok {
				return fmt.Errorf("invalid winner JSON Unicode escape")
			}
			if first >= 0xd800 && first <= 0xdbff {
				if index+12 > len(input) || input[index+6] != '\\' || input[index+7] != 'u' {
					return fmt.Errorf("unpaired winner JSON high surrogate")
				}
				second, ok := winnerHex4(input[index+8 : index+12])
				if !ok || second < 0xdc00 || second > 0xdfff {
					return fmt.Errorf("unpaired winner JSON high surrogate")
				}
				index += 12
				continue
			}
			if first >= 0xdc00 && first <= 0xdfff {
				return fmt.Errorf("unpaired winner JSON low surrogate")
			}
			index += 6
		default:
			index++
		}
	}
	if inString {
		return fmt.Errorf("unterminated winner JSON string")
	}
	return nil
}

func winnerDecimalZero(text string) bool {
	end := len(text)
	if index := strings.IndexAny(text, "eE"); index >= 0 {
		end = index
	}
	for index := 0; index < end; index++ {
		if text[index] >= '1' && text[index] <= '9' {
			return false
		}
	}
	return true
}

func winnerNumberSafe(text string) bool {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	if value == 0 {
		return winnerDecimalZero(text)
	}
	rational, ok := new(big.Rat).SetString(text)
	if !ok {
		return false
	}
	maximum := new(big.Rat).SetInt64(WinnerMaxSafeInteger)
	return new(big.Rat).Abs(rational).Cmp(maximum) <= 0
}

func validateWinnerJSONNumbers(input []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	if decoder.InputOffset() != int64(len(input)) {
		return fmt.Errorf("trailing data")
	}
	var walk func(any) error
	walk = func(current any) error {
		switch typed := current.(type) {
		case json.Number:
			if !winnerNumberSafe(typed.String()) {
				return fmt.Errorf("winner JSON contains a non-finite or unsafe number")
			}
		case []any:
			for _, item := range typed {
				if err := walk(item); err != nil {
					return err
				}
			}
		case map[string]any:
			for _, item := range typed {
				if err := walk(item); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(value)
}
