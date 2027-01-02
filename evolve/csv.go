package evolve

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

type CurvePoint struct {
	Generation   int
	UnseenMean   float64
	PracticeMean float64
	BestLabel    string
}

func (r *Report) WriteCSV(w io.Writer) error {
	if r == nil {
		return fmt.Errorf("report is nil")
	}
	return WriteCurvesCSV(w, r.Selection.Curve, r.RandomParents.Curve)
}

func WriteCurvesCSV(w io.Writer, selection, randomParents []CurvePoint) error {
	if w == nil {
		return fmt.Errorf("CSV writer is nil")
	}
	if len(selection) != len(randomParents) {
		return fmt.Errorf("matched arms have different curve lengths %d and %d", len(selection), len(randomParents))
	}
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{
		"generation",
		"selection_unseen_mean",
		"random_parent_unseen_mean",
		"selection_practice_mean",
		"random_parent_practice_mean",
		"selection_best",
		"random_parent_best",
	}); err != nil {
		return err
	}
	for i := range selection {
		if selection[i].Generation != randomParents[i].Generation {
			return fmt.Errorf("generation mismatch at row %d", i+1)
		}
		row := []string{
			strconv.Itoa(selection[i].Generation),
			formatScore(selection[i].UnseenMean),
			formatScore(randomParents[i].UnseenMean),
			formatScore(selection[i].PracticeMean),
			formatScore(randomParents[i].PracticeMean),
			selection[i].BestLabel,
			randomParents[i].BestLabel,
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func formatScore(score float64) string {
	return strconv.FormatFloat(score, 'g', -1, 64)
}
