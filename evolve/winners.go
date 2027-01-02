package evolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	WinnerJSONVersion       = 1
	WinnerMaxSafeInteger    = int64(9007199254740991)
	MaxWinnerJSONBytes      = 4 << 20
	MaxWinnerRows           = 4096
	MaxWinnerLabelBytes     = 256
	MaxWinnerLinks          = Stage6TotalNewLinks
	MaxWinnerMutationEvents = 256
	WinnerArmSelection      = "selection"
	WinnerArmRandomParents  = "random_parents"
)

type WinnerOutcomeCounts struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cut       int `json:"cut"`
}

type WinnerGrownLink struct {
	LinkID      int    `json:"link_id"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Strength    int    `json:"strength"`
}

type WinnerBoundary struct {
	OriginalWiring     string `json:"original_wiring"`
	BodyIdentity       string `json:"body_identity"`
	AddedNeurons       int    `json:"added_neurons"`
	PresentNeurons     int    `json:"present_neurons"`
	MaxAddedNeurons    int    `json:"max_added_neurons"`
	LifetimeNewLinks   int    `json:"lifetime_new_links"`
	PresentNewLinks    int    `json:"present_new_links"`
	FiringStopDisabled bool   `json:"firing_stop_disabled"`
}

type WinnerGenome struct {
	Label              string            `json:"label"`
	Appetite           float64           `json:"appetite"`
	Learning           float64           `json:"learning"`
	ForgettingRecovery float64           `json:"forgetting_recovery"`
	RewardCategory     string            `json:"reward_category"`
	RewardMagnitude    float64           `json:"reward_magnitude"`
	GrowthProbability  float64           `json:"growth_probability"`
	GrowthRate         float64           `json:"growth_rate"`
	GrownLinks         []WinnerGrownLink `json:"grown_links"`
	Boundary           WinnerBoundary    `json:"boundary"`
	Valid              bool              `json:"valid"`
	InvalidReason      string            `json:"invalid_reason"`
}

type WinnerMutationEvent struct {
	Field           string  `json:"field"`
	LinkID          int     `json:"link_id"`
	Before          float64 `json:"before"`
	After           float64 `json:"after"`
	Delta           float64 `json:"delta"`
	AppliedDelta    float64 `json:"applied_delta"`
	CategoryBefore  string  `json:"category_before"`
	CategoryAfter   string  `json:"category_after"`
	BeforeInt       int     `json:"before_int"`
	AfterInt        int     `json:"after_int"`
	IntDelta        int     `json:"int_delta"`
	AppliedIntDelta int     `json:"applied_int_delta"`
}

type WinnerBest struct {
	Genome           WinnerGenome          `json:"genome"`
	ParentLabel      string                `json:"parent_label"`
	MutationLog      []WinnerMutationEvent `json:"mutation_log"`
	PracticeMean     float64               `json:"practice_mean"`
	UnseenMean       float64               `json:"unseen_mean"`
	PracticeOutcomes WinnerOutcomeCounts   `json:"practice_outcomes"`
	UnseenOutcomes   WinnerOutcomeCounts   `json:"unseen_outcomes"`
}

type WinnerGeneration struct {
	Generation int        `json:"generation"`
	Best       WinnerBest `json:"best"`
}

type WinnerArm struct {
	Arm         string             `json:"arm"`
	Generations []WinnerGeneration `json:"generations"`
}

type WinnerExport struct {
	Version int         `json:"version"`
	Arms    []WinnerArm `json:"arms"`
}

func winnerFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && math.Abs(value) <= float64(WinnerMaxSafeInteger)
}

func winnerSafeInt(value int) bool {
	converted := int64(value)
	return converted >= -WinnerMaxSafeInteger && converted <= WinnerMaxSafeInteger && int64(int(converted)) == converted
}

func winnerText(value string, allowEmpty bool) error {
	if !utf8.ValidString(value) || len(value) > MaxWinnerLabelBytes || strings.ContainsRune(value, '\x00') || strings.ContainsAny(value, "<>") {
		return fmt.Errorf("invalid bounded text label")
	}
	if !allowEmpty && value == "" {
		return fmt.Errorf("text label is empty")
	}
	return nil
}

func winnerGenomeFromGo(genome Genome) WinnerGenome {
	links := make([]WinnerGrownLink, len(genome.GrownLinks))
	for index, link := range genome.GrownLinks {
		links[index] = WinnerGrownLink{LinkID: link.LinkID, Source: link.Source, Destination: link.Destination, Strength: link.Strength}
	}
	return WinnerGenome{
		Label: genome.Label, Appetite: genome.Appetite, Learning: genome.Learning,
		ForgettingRecovery: genome.ForgettingRecovery, RewardCategory: genome.RewardCategory,
		RewardMagnitude: genome.RewardMagnitude, GrowthProbability: genome.GrowthProbability,
		GrowthRate: genome.GrowthRate, GrownLinks: links,
		Boundary: WinnerBoundary{
			OriginalWiring: genome.Boundary.OriginalWiring, BodyIdentity: genome.Boundary.BodyIdentity,
			AddedNeurons: genome.Boundary.AddedNeurons, PresentNeurons: genome.Boundary.PresentNeurons,
			MaxAddedNeurons: genome.Boundary.MaxAddedNeurons, LifetimeNewLinks: genome.Boundary.LifetimeNewLinks,
			PresentNewLinks: genome.Boundary.PresentNewLinks, FiringStopDisabled: genome.Boundary.FiringStopDisabled,
		},
		Valid: genome.Valid, InvalidReason: genome.InvalidReason,
	}
}

func (genome WinnerGenome) goGenome() Genome {
	links := make([]GrownLink, len(genome.GrownLinks))
	for index, link := range genome.GrownLinks {
		links[index] = GrownLink{LinkID: link.LinkID, Source: link.Source, Destination: link.Destination, Strength: link.Strength}
	}
	return Genome{
		Label: genome.Label, Appetite: genome.Appetite, Learning: genome.Learning,
		ForgettingRecovery: genome.ForgettingRecovery, RewardCategory: genome.RewardCategory,
		RewardMagnitude: genome.RewardMagnitude, GrowthProbability: genome.GrowthProbability,
		GrowthRate: genome.GrowthRate, GrownLinks: links,
		Boundary: FixedBoundary{
			OriginalWiring: genome.Boundary.OriginalWiring, BodyIdentity: genome.Boundary.BodyIdentity,
			AddedNeurons: genome.Boundary.AddedNeurons, PresentNeurons: genome.Boundary.PresentNeurons,
			MaxAddedNeurons: genome.Boundary.MaxAddedNeurons, LifetimeNewLinks: genome.Boundary.LifetimeNewLinks,
			PresentNewLinks: genome.Boundary.PresentNewLinks, FiringStopDisabled: genome.Boundary.FiringStopDisabled,
		},
		Valid: genome.Valid, InvalidReason: genome.InvalidReason,
	}
}

func validateWinnerGenomeStructure(genome Genome) error {
	if err := winnerText(genome.Label, false); err != nil {
		return fmt.Errorf("genome label: %w", err)
	}
	if err := winnerText(genome.RewardCategory, true); err != nil {
		return fmt.Errorf("reward category: %w", err)
	}
	if err := winnerText(genome.Boundary.OriginalWiring, true); err != nil {
		return fmt.Errorf("original wiring: %w", err)
	}
	if err := winnerText(genome.Boundary.BodyIdentity, true); err != nil {
		return fmt.Errorf("body identity: %w", err)
	}
	if err := winnerText(genome.InvalidReason, true); err != nil {
		return fmt.Errorf("invalid reason: %w", err)
	}
	for _, value := range []float64{genome.Appetite, genome.Learning, genome.ForgettingRecovery, genome.RewardMagnitude, genome.GrowthProbability, genome.GrowthRate} {
		if !winnerFinite(value) {
			return fmt.Errorf("genome contains a non-finite or unsafe setting")
		}
	}
	for _, value := range []int{genome.Boundary.AddedNeurons, genome.Boundary.PresentNeurons, genome.Boundary.MaxAddedNeurons, genome.Boundary.LifetimeNewLinks, genome.Boundary.PresentNewLinks} {
		if !winnerSafeInt(value) {
			return fmt.Errorf("genome contains an unsafe integer")
		}
	}
	if len(genome.GrownLinks) > MaxWinnerLinks {
		return fmt.Errorf("too many grown links")
	}
	for _, link := range genome.GrownLinks {
		if !winnerSafeInt(link.LinkID) || !winnerSafeInt(link.Strength) {
			return fmt.Errorf("grown link has an unsafe ID or strength")
		}
		if err := winnerText(link.Source, true); err != nil {
			return fmt.Errorf("grown link source: %w", err)
		}
		if err := winnerText(link.Destination, true); err != nil {
			return fmt.Errorf("grown link destination: %w", err)
		}
	}
	return nil
}

func validateWinnerGenome(genome Genome) error {
	if err := validateWinnerGenomeStructure(genome); err != nil {
		return err
	}
	if genome.Valid && genome.InvalidReason != "" {
		return fmt.Errorf("valid genome has an invalid reason")
	}
	if !genome.Valid && genome.InvalidReason == "" {
		return fmt.Errorf("invalid genome has no reason")
	}
	if genome.Valid {
		return ValidateGenome(genome)
	}
	return nil
}

func validateWinnerMutation(event MutationEvent) error {
	return validateWinnerMutationForValidity(event, true)
}

func validateWinnerMutationForValidity(event MutationEvent, valid bool) error {
	if !winnerSafeInt(event.LinkID) || !winnerSafeInt(event.BeforeInt) || !winnerSafeInt(event.AfterInt) || !winnerSafeInt(event.IntDelta) || !winnerSafeInt(event.AppliedIntDelta) {
		return fmt.Errorf("mutation event contains an unsafe integer")
	}
	for _, value := range []float64{event.Before, event.After, event.Delta, event.AppliedDelta} {
		if !winnerFinite(value) {
			return fmt.Errorf("mutation event contains a non-finite or unsafe number")
		}
	}
	if event.Field == MutationRewardCategory {
		if err := winnerText(event.CategoryBefore, true); err != nil {
			return fmt.Errorf("category before: %w", err)
		}
		if err := winnerText(event.CategoryAfter, true); err != nil {
			return fmt.Errorf("category after: %w", err)
		}
	}
	switch event.Field {
	case MutationAppetite, MutationLearning, MutationForgettingRecovery, MutationRewardMagnitude, MutationGrowthProbability, MutationGrowthRate:
		if event.LinkID != 0 || event.CategoryBefore != "" || event.CategoryAfter != "" || event.BeforeInt != 0 || event.AfterInt != 0 || event.IntDelta != 0 || event.AppliedIntDelta != 0 {
			return fmt.Errorf("scalar mutation event has unrelated fields")
		}
		limit := 0.01
		if event.Field == MutationAppetite {
			limit = 0.05
		}
		if event.Delta < -limit || event.Delta > limit {
			return fmt.Errorf("scalar mutation requested delta is outside the Mutate range")
		}
		if event.AppliedDelta != event.After-event.Before {
			return fmt.Errorf("scalar mutation applied delta does not match before and after")
		}
		if event.After < 0 || event.After > 1 || valid && (event.Before < 0 || event.Before > 1) {
			return fmt.Errorf("scalar mutation value is outside [0,1]")
		}
	case MutationRewardCategory:
		if event.LinkID != 0 || event.Before != 0 || event.After != 0 || event.Delta != 0 || event.AppliedDelta != 0 || event.BeforeInt != 0 || event.AfterInt != 0 || event.IntDelta != 0 || event.AppliedIntDelta != 0 {
			return fmt.Errorf("category mutation event has unrelated fields")
		}
		afterValid := false
		for _, category := range RewardCategoryChoices() {
			afterValid = afterValid || event.CategoryAfter == category
		}
		if !afterValid || event.CategoryBefore == event.CategoryAfter {
			return fmt.Errorf("category mutation event has invalid categories")
		}
		if valid {
			beforeValid := false
			for _, category := range RewardCategoryChoices() {
				beforeValid = beforeValid || event.CategoryBefore == category
			}
			if !beforeValid {
				return fmt.Errorf("category mutation event has invalid categories")
			}
		}
	case MutationGrownLink:
		if event.Before != 0 || event.After != 0 || event.Delta != 0 || event.AppliedDelta != 0 || event.CategoryBefore != "" || event.CategoryAfter != "" {
			return fmt.Errorf("grown-link mutation event has unrelated fields")
		}
		if event.AfterInt < 0 || event.AfterInt > 255 || valid && (event.BeforeInt < 0 || event.BeforeInt > 255) {
			return fmt.Errorf("grown-link mutation event has invalid integer values")
		}
		if int64(event.AppliedIntDelta) != int64(event.AfterInt)-int64(event.BeforeInt) {
			return fmt.Errorf("grown-link mutation applied delta does not match before and after")
		}
		if event.IntDelta == 0 || event.IntDelta < -8 || event.IntDelta > 8 {
			return fmt.Errorf("grown-link mutation requested delta is outside the Mutate range")
		}
	default:
		return fmt.Errorf("unknown mutation field %q", event.Field)
	}
	return nil
}

func validateWinnerOutcomeCounts(counts WinnerOutcomeCounts) error {
	for _, value := range []int{counts.Total, counts.Completed, counts.Failed, counts.Cut} {
		if !winnerSafeInt(value) || value < 0 {
			return fmt.Errorf("outcome count is negative or unsafe")
		}
	}
	if counts.Completed > counts.Total || counts.Failed > counts.Total || counts.Completed != counts.Total-counts.Failed || counts.Cut > counts.Total || counts.Cut > counts.Failed {
		return fmt.Errorf("outcome counts are inconsistent")
	}
	return nil
}

func winnerCounts(runs []RunOutcome) WinnerOutcomeCounts {
	summary := Summarize(runs)
	return WinnerOutcomeCounts{Total: summary.Denominator, Completed: summary.Completed, Failed: summary.Failed, Cut: summary.Cut}
}

func validateWinnerBest(best WinnerBest) error {
	if err := validateWinnerGenome(best.Genome.goGenome()); err != nil {
		return fmt.Errorf("invalid genome: %w", err)
	}
	if err := winnerText(best.ParentLabel, false); err != nil {
		return fmt.Errorf("parent label: %w", err)
	}
	if len(best.MutationLog) > MaxWinnerMutationEvents {
		return fmt.Errorf("mutation log exceeds %d events", MaxWinnerMutationEvents)
	}
	for _, event := range best.MutationLog {
		if err := validateWinnerMutationForValidity(MutationEvent{
			Field: MutationField(event.Field), LinkID: event.LinkID, Before: event.Before, After: event.After,
			Delta: event.Delta, AppliedDelta: event.AppliedDelta, CategoryBefore: event.CategoryBefore,
			CategoryAfter: event.CategoryAfter, BeforeInt: event.BeforeInt, AfterInt: event.AfterInt,
			IntDelta: event.IntDelta, AppliedIntDelta: event.AppliedIntDelta,
		}, best.Genome.Valid); err != nil {
			return err
		}
	}
	if !winnerFinite(best.PracticeMean) || best.PracticeMean < 0 || !winnerFinite(best.UnseenMean) || best.UnseenMean < 0 {
		return fmt.Errorf("winner mean is negative, non-finite, or unsafe")
	}
	if err := validateWinnerOutcomeCounts(best.PracticeOutcomes); err != nil {
		return fmt.Errorf("practice outcomes: %w", err)
	}
	if err := validateWinnerOutcomeCounts(best.UnseenOutcomes); err != nil {
		return fmt.Errorf("unseen outcomes: %w", err)
	}
	return nil
}

func winnerBestFromCandidate(candidate Candidate) (WinnerBest, error) {
	if len(candidate.Genome.GrownLinks) > MaxWinnerLinks {
		return WinnerBest{}, fmt.Errorf("grown links exceed %d", MaxWinnerLinks)
	}
	if len(candidate.MutationLog) > MaxWinnerMutationEvents {
		return WinnerBest{}, fmt.Errorf("mutation log exceeds %d events", MaxWinnerMutationEvents)
	}
	best := WinnerBest{
		Genome: winnerGenomeFromGo(candidate.Genome), ParentLabel: candidate.ParentLabel,
		MutationLog:  make([]WinnerMutationEvent, len(candidate.MutationLog)),
		PracticeMean: candidate.PracticeMean, UnseenMean: candidate.UnseenMean,
		PracticeOutcomes: winnerCounts(candidate.PracticeRuns), UnseenOutcomes: winnerCounts(candidate.UnseenRuns),
	}
	for index, event := range candidate.MutationLog {
		best.MutationLog[index] = WinnerMutationEvent{
			Field: string(event.Field), LinkID: event.LinkID, Before: event.Before, After: event.After,
			Delta: event.Delta, AppliedDelta: event.AppliedDelta, CategoryBefore: event.CategoryBefore,
			CategoryAfter: event.CategoryAfter, BeforeInt: event.BeforeInt, AfterInt: event.AfterInt,
			IntDelta: event.IntDelta, AppliedIntDelta: event.AppliedIntDelta,
		}
	}
	if err := validateWinnerBest(best); err != nil {
		return WinnerBest{}, err
	}
	return best, nil
}

func makeWinnerExport(report *Report) (*WinnerExport, error) {
	if report == nil {
		return nil, fmt.Errorf("report is nil")
	}
	if len(report.Selection.Generations) != len(report.RandomParents.Generations) {
		return nil, fmt.Errorf("arms have different generation counts")
	}
	if len(report.Selection.Generations) > MaxWinnerRows || len(report.RandomParents.Generations) > MaxWinnerRows {
		return nil, fmt.Errorf("winner export exceeds %d rows per arm", MaxWinnerRows)
	}
	arms := make([]WinnerArm, 2)
	for armIndex, source := range []ArmReport{report.Selection, report.RandomParents} {
		armName := WinnerArmSelection
		if armIndex == 1 {
			armName = WinnerArmRandomParents
		}
		generations := make([]WinnerGeneration, len(source.Generations))
		for index, generation := range source.Generations {
			if generation.Number <= 0 {
				return nil, fmt.Errorf("arm %s has non-positive generation %d at row %d", armName, generation.Number, index+1)
			}
			best, err := winnerBestFromCandidate(generation.Best)
			if err != nil {
				return nil, fmt.Errorf("arm %s generation %d: %w", armName, generation.Number, err)
			}
			generations[index] = WinnerGeneration{Generation: generation.Number, Best: best}
		}
		arms[armIndex] = WinnerArm{Arm: armName, Generations: generations}
	}
	export := &WinnerExport{Version: WinnerJSONVersion, Arms: arms}
	if err := validateWinnerExport(export); err != nil {
		return nil, err
	}
	return export, nil
}

type winnerBoundedBuffer struct {
	bytes.Buffer
}

func (buffer *winnerBoundedBuffer) Write(data []byte) (int, error) {
	if buffer.Len()+len(data) > MaxWinnerJSONBytes+1 {
		return 0, fmt.Errorf("winner JSON exceeds %d bytes", MaxWinnerJSONBytes)
	}
	return buffer.Buffer.Write(data)
}

func MarshalWinnerJSON(report *Report) ([]byte, error) {
	export, err := makeWinnerExport(report)
	if err != nil {
		return nil, err
	}
	var buffer winnerBoundedBuffer
	if err := json.NewEncoder(&buffer).Encode(export); err != nil {
		return nil, err
	}
	data := buffer.Bytes()
	if len(data) != 0 && data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
	}
	if len(data) > MaxWinnerJSONBytes {
		return nil, fmt.Errorf("winner JSON exceeds %d bytes", MaxWinnerJSONBytes)
	}
	return data, nil
}

func ExportWinners(report *Report) ([]byte, error) {
	return MarshalWinnerJSON(report)
}

func MadeUpWinnerReport() *Report {
	report := &Report{}
	report.Selection.Generations = make([]Generation, 3)
	report.RandomParents.Generations = make([]Generation, 3)
	for generation := 1; generation <= 3; generation++ {
		for armIndex := 0; armIndex < 2; armIndex++ {
			armName := WinnerArmSelection
			if armIndex == 1 {
				armName = WinnerArmRandomParents
			}
			label := fmt.Sprintf("made-up-g%03d-%s", generation, armName)
			genome := DefaultAncestor()
			genome.Label = label
			genome.Appetite = float64(generation) / 10
			genome.Learning = float64(armIndex+1) / 10
			genome.ForgettingRecovery = 0.25 + float64(generation)*0.05
			genome.RewardCategory = RewardCategoryChoices()[(generation+armIndex)%len(RewardCategoryChoices())]
			genome.RewardMagnitude = 0.4 + float64(armIndex)*0.1
			genome.GrowthProbability = 0.5 + float64(generation)*0.1
			genome.GrowthRate = 0.6 + float64(armIndex)*0.1
			linkID := generation*10 + armIndex + 1
			strength := 1 + (generation+armIndex)%20
			genome.GrownLinks = []GrownLink{{LinkID: linkID, Source: fmt.Sprintf("made-up-source-%d", linkID), Destination: fmt.Sprintf("made-up-output-%d", linkID), Strength: strength}}
			genome.Boundary.OriginalWiring = "made-up-original-wiring"
			genome.Boundary.BodyIdentity = "made-up-body-identity"
			genome.Boundary.AddedNeurons = 1
			genome.Boundary.PresentNeurons = 1
			genome.Boundary.MaxAddedNeurons = Stage6NeuronCap
			genome.Boundary.LifetimeNewLinks = 1
			genome.Boundary.PresentNewLinks = 1
			genome.Valid = true
			parentLabel := "made-up-ancestor"
			if generation > 1 {
				parentLabel = fmt.Sprintf("made-up-g%03d-%s", generation-1, armName)
			}
			categoryBefore := RewardA
			if genome.RewardCategory == RewardA {
				categoryBefore = RewardB
			}
			practiceRuns := []RunOutcome{{Completed: true, PrimaryScore: generation + armIndex}, {Completed: false, Failed: true, Cut: true}}
			unseenRuns := []RunOutcome{{Completed: true, PrimaryScore: generation + 1}, {Completed: true, PrimaryScore: generation + 2}, {Completed: false, Failed: true, Cut: true}}
			candidate := Candidate{
				Genome: genome, ParentLabel: parentLabel,
				MutationLog: []MutationEvent{
					{Field: MutationAppetite, Before: genome.Appetite, After: genome.Appetite, Delta: 0, AppliedDelta: 0},
					{Field: MutationRewardCategory, CategoryBefore: categoryBefore, CategoryAfter: genome.RewardCategory},
					{Field: MutationGrownLink, LinkID: linkID, BeforeInt: strength - 1, AfterInt: strength, IntDelta: 1, AppliedIntDelta: 1},
				},
				PracticeRuns: practiceRuns, PracticeMean: MeanScore(practiceRuns),
				UnseenRuns: unseenRuns, UnseenMean: MeanScore(unseenRuns),
			}
			winnerGeneration := Generation{Number: generation, Best: candidate, UnseenMean: candidate.UnseenMean}
			if armIndex == 0 {
				report.Selection.Generations[generation-1] = winnerGeneration
			} else {
				report.RandomParents.Generations[generation-1] = winnerGeneration
			}
		}
	}
	return report
}

func MadeUpWinnerJSON() ([]byte, error) {
	return MarshalWinnerJSON(MadeUpWinnerReport())
}
