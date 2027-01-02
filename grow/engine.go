package grow

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
)

const (
	InitialLinkStrength       = 1
	NeuronSmellInputs         = 3
	NeuronOutputs             = 2
	NeuronInitializationLinks = NeuronSmellInputs + NeuronOutputs
	MaxNewLinksPerCell        = 8
	MaxTotalNewLinks          = 4096
	MaxGrownNeurons           = 625
	ActivityWindowMS          = int64(300)
	FiringWindowMS            = int64(50)
	FiringThreshold           = int64(5000)
	CheckpointIntervalMS      = int64(500)
	LinkMinimumAgeMS          = int64(2000)
	NeuronMinimumAgeMS        = int64(4000)
	UseWindowMS               = int64(2000)
)

type Arm string

const (
	ArmLearner Arm = "learner"
	ArmRewirer Arm = "rewirer"
	ArmGrower  Arm = "grower"
)

type Control string

const (
	ControlExperimental Control = "experimental"
	ControlGrowthOff    Control = "growth_off"
	ControlRandomLinks  Control = "random_links"
	ControlRandomGrower Control = "random_grower"
)

type Role string

const (
	RoleMemory       Role = "memory"
	RoleMemoryOutput Role = "memory_output"
	RoleExternal     Role = "external"
	RoleSmell        Role = "smell"
	RoleAppetite     Role = "appetite"
)

type Origin string

const (
	OriginOriginal        Origin = "original"
	OriginLearnedOriginal Origin = "learned_original"
	OriginGrown           Origin = "grown"
)

type RandomSource interface {
	Intn(n int) int
}

type NeuronSpec struct {
	ID   string
	Role Role
}

type LinkSpec struct {
	ID          string
	Source      string
	Destination string
	Strength    int
	Learnable   bool
	Appetite    bool
}

type Config struct {
	Arm                  Arm
	Control              Control
	Seed                 int64
	Random               RandomSource
	Neurons              []NeuronSpec
	Links                []LinkSpec
	EligibleSources      []string
	EligibleDestinations []string
	SmellInputs          []string
	SpareNeurons         []string
	AblateAppetite       bool
	Budget               *Budget
}

type Budget struct {
	Links   int
	Neurons int
}

type Event struct {
	TimeMS          int64
	Generation      int64
	Spikes          map[string]int
	Reward          bool
	Punishment      bool
	LinkSource      string
	LinkDestination string
	NeuronRequest   bool
}

type Neuron struct {
	ID               string
	Role             Role
	Origin           Origin
	Removed          bool
	CreatedAtMS      int64
	CreationSequence uint64
	RemovedAtMS      int64
	RemovalSequence  uint64
	RemovalReason    string
	Spikes           int64
}

type Link struct {
	ID               string
	Source           string
	Destination      string
	Strength         int
	InitialStrength  int
	Origin           Origin
	Learnable        bool
	Appetite         bool
	Disabled         bool
	Ablated          bool
	Removed          bool
	CreatedAtMS      int64
	CreationSequence uint64
	RemovedAtMS      int64
	RemovalSequence  uint64
	RemovalReason    string
}

type Totals struct {
	AddedLinks          int
	AddedNeurons        int
	InitializationLinks int
	PresentGrownLinks   int
	PresentGrownNeurons int
}

type AuditEvent string

const (
	AuditLinkAdded     AuditEvent = "link_added"
	AuditLinkRemoved   AuditEvent = "link_removed"
	AuditNeuronAdded   AuditEvent = "neuron_added"
	AuditNeuronRemoved AuditEvent = "neuron_removed"
	AuditRejected      AuditEvent = "rejected"
)

type StrengthValue struct {
	Value         int
	NotApplicable bool
}

type AuditRecord struct {
	Sequence         uint64
	Tick             int64
	TimeMS           int64
	Generation       int64
	EventType        AuditEvent
	Reason           string
	Trigger          string
	Source           string
	Destination      string
	NeuronID         string
	Origin           Origin
	InitialStrength  StrengthValue
	Strength         StrengthValue
	CreationID       string
	CreationSequence uint64
	Operation        string
}

type MatchResult struct {
	Complete bool
	Reason   string
	Left     Totals
	Right    Totals
}

var (
	ErrInvalidOperation  = errors.New("invalid growth operation")
	ErrArmNotAllowed     = errors.New("arm does not permit growth")
	ErrGrowthDisabled    = errors.New("growth is disabled")
	ErrBudget            = errors.New("growth budget cannot satisfy the requested addition")
	ErrFiringStop        = errors.New("overall firing stop is active")
	ErrActivity          = errors.New("activity window requirement not satisfied")
	ErrCap               = errors.New("growth cap exceeded")
	ErrInvalidEndpoint   = errors.New("invalid growth endpoint")
	ErrDuplicateLink     = errors.New("link slot is not empty")
	ErrOriginalProtected = errors.New("original wiring is protected")
	ErrInvalidFixture    = errors.New("invalid synthetic fixture")
	ErrNoNeuronSlot      = errors.New("no spare memory neuron slot")
	ErrInvalidRandom     = errors.New("invalid random source result")
	ErrTimeOrder         = errors.New("event time moved backwards")
)

type linkPair struct {
	source      string
	destination string
}

type Engine struct {
	arm                    Arm
	control                Control
	budget                 *Budget
	random                 RandomSource
	neurons                map[string]*Neuron
	links                  map[string]*Link
	pairLinks              map[linkPair]*Link
	eligibleSources        []string
	eligibleDestinations   []string
	eligibleDestinationSet map[string]bool
	eligibleSourceSet      map[string]bool
	smellInputs            []string
	spareNeurons           []string
	spareNeuronSet         map[string]bool
	nowMS                  int64
	generation             int64
	cellSpikes             map[string][]int64
	windowTotals           map[int64]int64
	nextWindow             int64
	nextCheckpoint         int64
	consecutiveHigh        int
	firingStopped          bool
	perCellNew             map[string]int
	lifetimeLinks          int
	lifetimeNeurons        int
	presentLinks           int
	presentNeurons         int
	initializationLinks    int
	audit                  []AuditRecord
	nextSequence           uint64
	nextLinkID             uint64
}

func NewEngine(config Config) (*Engine, error) {
	if config.Arm != ArmLearner && config.Arm != ArmRewirer && config.Arm != ArmGrower {
		return nil, fmt.Errorf("%w: unknown arm %q", ErrInvalidFixture, config.Arm)
	}
	if config.Control == "" {
		config.Control = ControlExperimental
	}
	switch config.Control {
	case ControlExperimental, ControlGrowthOff:
	case ControlRandomLinks:
		if config.Arm != ArmRewirer {
			return nil, fmt.Errorf("%w: random-link control requires Rewirer", ErrInvalidFixture)
		}
	case ControlRandomGrower:
		if config.Arm != ArmGrower {
			return nil, fmt.Errorf("%w: random-Grower control requires Grower", ErrInvalidFixture)
		}
	default:
		return nil, fmt.Errorf("%w: unknown control %q", ErrInvalidFixture, config.Control)
	}
	var budget *Budget
	if config.Budget != nil {
		value := *config.Budget
		if value.Links < 0 || value.Neurons < 0 || (value.Neurons > 0 && config.Arm != ArmGrower) || (config.Control == ControlRandomLinks && value.Neurons != 0) || (config.Control == ControlGrowthOff && (value.Links != 0 || value.Neurons != 0)) {
			return nil, fmt.Errorf("%w: invalid growth budget for arm/control", ErrInvalidFixture)
		}
		budget = &value
	}
	e := &Engine{
		arm:                    config.Arm,
		control:                config.Control,
		budget:                 budget,
		random:                 config.Random,
		neurons:                make(map[string]*Neuron),
		links:                  make(map[string]*Link),
		pairLinks:              make(map[linkPair]*Link),
		eligibleSources:        cloneStrings(config.EligibleSources),
		eligibleDestinations:   cloneStrings(config.EligibleDestinations),
		eligibleDestinationSet: make(map[string]bool),
		eligibleSourceSet:      make(map[string]bool),
		smellInputs:            cloneStrings(config.SmellInputs),
		spareNeurons:           cloneStrings(config.SpareNeurons),
		spareNeuronSet:         make(map[string]bool),
		cellSpikes:             make(map[string][]int64),
		windowTotals:           make(map[int64]int64),
		nextCheckpoint:         CheckpointIntervalMS,
		perCellNew:             make(map[string]int),
	}
	if e.random == nil {
		e.random = rand.New(rand.NewSource(config.Seed))
	}
	for _, spec := range config.Neurons {
		if spec.ID == "" || !validRole(spec.Role) {
			return nil, fmt.Errorf("%w: malformed neuron %q", ErrInvalidFixture, spec.ID)
		}
		if _, exists := e.neurons[spec.ID]; exists {
			return nil, fmt.Errorf("%w: duplicate neuron %q", ErrInvalidFixture, spec.ID)
		}
		e.neurons[spec.ID] = &Neuron{ID: spec.ID, Role: spec.Role, Origin: OriginOriginal}
	}
	if len(e.spareNeurons) == 0 {
		for i := 1; i <= MaxGrownNeurons; i++ {
			e.spareNeurons = append(e.spareNeurons, fmt.Sprintf("demo-grown-memory-%04d", i))
		}
	}
	for _, id := range e.spareNeurons {
		if id == "" || e.spareNeuronSet[id] {
			return nil, fmt.Errorf("%w: malformed or duplicate spare neuron %q", ErrInvalidFixture, id)
		}
		if _, exists := e.neurons[id]; exists {
			return nil, fmt.Errorf("%w: spare neuron %q is already original", ErrInvalidFixture, id)
		}
		e.spareNeuronSet[id] = true
	}
	appetiteLinks := 0
	for _, spec := range config.Links {
		if spec.ID == "" || spec.Strength < 0 {
			return nil, fmt.Errorf("%w: malformed link %q", ErrInvalidFixture, spec.ID)
		}
		if _, exists := e.links[spec.ID]; exists {
			return nil, fmt.Errorf("%w: duplicate link %q", ErrInvalidFixture, spec.ID)
		}
		source, sourceOK := e.neurons[spec.Source]
		destination, destinationOK := e.neurons[spec.Destination]
		if !sourceOK || !destinationOK {
			return nil, fmt.Errorf("%w: link %q has an unknown endpoint", ErrInvalidFixture, spec.ID)
		}
		pair := linkPair{source: spec.Source, destination: spec.Destination}
		if _, exists := e.pairLinks[pair]; exists {
			return nil, fmt.Errorf("%w: duplicate endpoint pair for link %q", ErrInvalidFixture, spec.ID)
		}
		if spec.Appetite {
			appetiteLinks++
			if source.Role != RoleMemory || destination.Role != RoleAppetite {
				return nil, fmt.Errorf("%w: appetite link %q must run from memory to appetite", ErrInvalidFixture, spec.ID)
			}
		}
		origin := OriginOriginal
		if spec.Learnable {
			origin = OriginLearnedOriginal
		}
		link := &Link{
			ID:              spec.ID,
			Source:          spec.Source,
			Destination:     spec.Destination,
			Strength:        spec.Strength,
			InitialStrength: spec.Strength,
			Origin:          origin,
			Learnable:       spec.Learnable,
			Appetite:        spec.Appetite,
		}
		if spec.Appetite && config.AblateAppetite {
			link.Disabled = true
			link.Ablated = true
		}
		e.links[spec.ID] = link
		e.pairLinks[pair] = link
	}
	if config.AblateAppetite && appetiteLinks != 1 {
		return nil, fmt.Errorf("%w: appetite ablation requires exactly one hand-written appetite link", ErrInvalidFixture)
	}
	if appetiteLinks > 1 {
		return nil, fmt.Errorf("%w: multiple hand-written appetite links", ErrInvalidFixture)
	}
	for _, id := range e.eligibleSources {
		if e.eligibleSourceSet[id] {
			return nil, fmt.Errorf("%w: duplicate eligible source %q", ErrInvalidFixture, id)
		}
		e.eligibleSourceSet[id] = true
		if neuron, ok := e.neurons[id]; ok {
			if neuron.Role != RoleMemory {
				return nil, fmt.Errorf("%w: eligible source %q is not memory", ErrInvalidFixture, id)
			}
		} else if !e.spareNeuronSet[id] {
			return nil, fmt.Errorf("%w: unknown eligible source %q", ErrInvalidFixture, id)
		}
	}
	for _, id := range e.eligibleDestinations {
		if e.eligibleDestinationSet[id] {
			return nil, fmt.Errorf("%w: duplicate eligible destination %q", ErrInvalidFixture, id)
		}
		e.eligibleDestinationSet[id] = true
		neuron, ok := e.neurons[id]
		if !ok || (neuron.Role != RoleMemoryOutput && neuron.Role != RoleExternal) {
			return nil, fmt.Errorf("%w: ineligible destination %q", ErrInvalidFixture, id)
		}
	}
	smellSet := make(map[string]bool)
	for _, id := range e.smellInputs {
		if smellSet[id] {
			return nil, fmt.Errorf("%w: duplicate smell input %q", ErrInvalidFixture, id)
		}
		smellSet[id] = true
		neuron, ok := e.neurons[id]
		if !ok || neuron.Role != RoleSmell {
			return nil, fmt.Errorf("%w: ineligible smell input %q", ErrInvalidFixture, id)
		}
	}
	return e, nil
}

func validRole(role Role) bool {
	switch role {
	case RoleMemory, RoleMemoryOutput, RoleExternal, RoleSmell, RoleAppetite:
		return true
	default:
		return false
	}
}

func cloneStrings(values []string) []string {
	return append([]string(nil), values...)
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (e *Engine) Links() []Link {
	ids := sortedKeys(e.links)
	result := make([]Link, 0, len(ids))
	for _, id := range ids {
		result = append(result, *e.links[id])
	}
	return result
}

func (e *Engine) Neurons() []Neuron {
	ids := sortedKeys(e.neurons)
	result := make([]Neuron, 0, len(ids))
	for _, id := range ids {
		result = append(result, *e.neurons[id])
	}
	return result
}

func (e *Engine) Link(id string) (Link, bool) {
	link, ok := e.links[id]
	if !ok {
		return Link{}, false
	}
	return *link, true
}

func (e *Engine) Neuron(id string) (Neuron, bool) {
	neuron, ok := e.neurons[id]
	if !ok {
		return Neuron{}, false
	}
	return *neuron, true
}

func (e *Engine) Audit() []AuditRecord {
	return append([]AuditRecord(nil), e.audit...)
}

func (e *Engine) Totals() Totals {
	return Totals{
		AddedLinks:          e.lifetimeLinks,
		AddedNeurons:        e.lifetimeNeurons,
		InitializationLinks: e.initializationLinks,
		PresentGrownLinks:   e.presentLinks,
		PresentGrownNeurons: e.presentNeurons,
	}
}

func (e *Engine) Budget() (Budget, bool) {
	if e.budget == nil {
		return Budget{}, false
	}
	return *e.budget, true
}

func (e *Engine) FiringStopped() bool {
	return e.firingStopped
}

func (e *Engine) ApplyEvent(event Event) error {
	if event.TimeMS < e.nowMS || event.TimeMS < 0 || event.Generation < 0 || event.Generation < e.generation {
		return ErrTimeOrder
	}
	if event.Reward && event.Punishment {
		return fmt.Errorf("%w: reward and punishment are mutually exclusive", ErrInvalidOperation)
	}
	if event.NeuronRequest && (event.LinkSource != "" || event.LinkDestination != "") {
		return fmt.Errorf("%w: neuron and link requests are mutually exclusive", ErrInvalidOperation)
	}
	if (event.LinkSource == "") != (event.LinkDestination == "") {
		return fmt.Errorf("%w: a requested link needs both endpoints", ErrInvalidOperation)
	}
	if (event.NeuronRequest || event.LinkSource != "") && !event.Reward && !event.Punishment {
		return fmt.Errorf("%w: growth requests require reward or punishment", ErrInvalidOperation)
	}
	if err := e.validateSpikes(event.Spikes); err != nil {
		return err
	}
	e.generation = event.Generation
	if err := e.processTime(event.TimeMS); err != nil {
		return err
	}
	e.recordSpikes(event.TimeMS, event.Spikes)
	e.nowMS = event.TimeMS
	if event.Reward || event.Punishment {
		trigger := "reward"
		if event.Punishment {
			trigger = "punishment"
		}
		if event.NeuronRequest {
			return e.addNeuron(event.TimeMS, trigger)
		}
		if event.LinkSource != "" {
			return e.addRewardLink(event.LinkSource, event.LinkDestination, event.TimeMS, trigger)
		}
		return e.automaticGrowth(event.TimeMS, trigger)
	}
	return nil
}

func (e *Engine) RecordSpikes(timeMS int64, spikes map[string]int) error {
	return e.ApplyEvent(Event{TimeMS: timeMS, Generation: e.generation, Spikes: spikes})
}

func (e *Engine) Advance(timeMS int64) error {
	if timeMS < e.nowMS || timeMS < 0 {
		return ErrTimeOrder
	}
	if err := e.processTime(timeMS); err != nil {
		return err
	}
	e.nowMS = timeMS
	return nil
}

func (e *Engine) Reward(timeMS int64) error {
	return e.ApplyEvent(Event{TimeMS: timeMS, Generation: e.generation, Reward: true})
}

func (e *Engine) Punishment(timeMS int64) error {
	return e.ApplyEvent(Event{TimeMS: timeMS, Generation: e.generation, Punishment: true})
}

func (e *Engine) validateSpikes(spikes map[string]int) error {
	for _, cell := range sortedKeys(spikes) {
		neuron, ok := e.neurons[cell]
		if !ok || neuron.Removed || spikes[cell] < 0 {
			return fmt.Errorf("%w: invalid spike event for %q", ErrInvalidOperation, cell)
		}
	}
	return nil
}

func (e *Engine) recordSpikes(timeMS int64, spikes map[string]int) {
	for _, cell := range sortedKeys(spikes) {
		count := spikes[cell]
		if count == 0 {
			continue
		}
		e.cellSpikes[cell] = append(e.cellSpikes[cell], timeMS)
		e.neurons[cell].Spikes += int64(count)
		window := timeMS / FiringWindowMS
		e.windowTotals[window] += int64(count)
	}
}

func (e *Engine) processTime(timeMS int64) error {
	for (e.nextWindow+1)*FiringWindowMS <= timeMS {
		window := e.nextWindow
		if e.windowTotals[window] > FiringThreshold {
			e.consecutiveHigh++
		} else {
			e.consecutiveHigh = 0
		}
		if e.consecutiveHigh >= 2 {
			e.firingStopped = true
		}
		e.nextWindow++
	}
	for e.nextCheckpoint <= timeMS {
		if err := e.validateCaps(); err != nil {
			return err
		}
		e.prune(e.nextCheckpoint)
		e.nextCheckpoint += CheckpointIntervalMS
	}
	return nil
}

func (e *Engine) validateCaps() error {
	for _, id := range sortedKeys(e.perCellNew) {
		if e.perCellNew[id] > MaxNewLinksPerCell {
			return fmt.Errorf("%w: %s has %d new links", ErrCap, id, e.perCellNew[id])
		}
	}
	if e.lifetimeLinks > MaxTotalNewLinks || e.presentLinks > MaxTotalNewLinks {
		return fmt.Errorf("%w: total new-link cap", ErrCap)
	}
	if e.lifetimeNeurons > MaxGrownNeurons || e.presentNeurons > MaxGrownNeurons {
		return fmt.Errorf("%w: total new-neuron cap", ErrCap)
	}
	return nil
}

func (e *Engine) activeInRange(cell string, start, end int64) bool {
	if end <= start {
		return false
	}
	times := e.cellSpikes[cell]
	index := sort.Search(len(times), func(i int) bool { return times[i] >= start })
	return index < len(times) && times[index] < end
}

func (e *Engine) hasSpikesInTrailingWindow(cell string, timeMS int64) bool {
	return e.activeInRange(cell, timeMS-UseWindowMS, timeMS)
}

func (e *Engine) anyMemoryActive(timeMS int64) bool {
	for _, id := range sortedKeys(e.neurons) {
		neuron := e.neurons[id]
		if neuron.Role == RoleMemory && e.activeInRange(id, timeMS-ActivityWindowMS, timeMS) {
			return true
		}
	}
	return false
}

func (e *Engine) automaticGrowth(timeMS int64, trigger string) error {
	if !e.canGrowLinks() {
		return nil
	}
	linksReached := e.budget != nil && e.lifetimeLinks >= e.budget.Links
	neuronsReached := e.budget != nil && e.lifetimeNeurons >= e.budget.Neurons
	if linksReached && (e.arm != ArmGrower || neuronsReached) {
		return nil
	}
	if e.arm == ArmGrower && !e.anyMemoryActive(timeMS) {
		if e.budget != nil {
			if neuronsReached {
				return nil
			}
			if e.lifetimeLinks+NeuronInitializationLinks > e.budget.Links {
				return e.rejectNeuron("", timeMS, trigger, ErrBudget)
			}
		}
		return e.addNeuron(timeMS, trigger)
	}
	if linksReached {
		return nil
	}
	candidates := e.rewardCandidates(timeMS)
	if len(candidates) == 0 {
		return nil
	}
	choice := candidates[0]
	if e.control == ControlRandomLinks || e.control == ControlRandomGrower {
		index, err := e.randomIndex(len(candidates))
		if err != nil {
			return e.rejectLink(candidates[0], timeMS, trigger, err)
		}
		choice = candidates[index]
	}
	return e.addRewardLink(choice.source, choice.destination, timeMS, trigger)
}

func (e *Engine) rewardCandidates(timeMS int64) []linkPair {
	var candidates []linkPair
	for _, source := range e.sourceIDs() {
		neuron, ok := e.neurons[source]
		if !ok || neuron.Removed || neuron.Role != RoleMemory || !e.activeInRange(source, timeMS-ActivityWindowMS, timeMS) {
			continue
		}
		for _, destination := range e.eligibleDestinations {
			destinationNeuron, ok := e.neurons[destination]
			if !ok || destinationNeuron.Removed || !e.activeInRange(destination, timeMS-ActivityWindowMS, timeMS) {
				continue
			}
			pair := linkPair{source: source, destination: destination}
			if _, exists := e.pairLinks[pair]; exists {
				continue
			}
			candidates = append(candidates, pair)
		}
	}
	return candidates
}

func (e *Engine) sourceIDs() []string {
	if len(e.eligibleSources) > 0 {
		return cloneStrings(e.eligibleSources)
	}
	var ids []string
	for _, id := range sortedKeys(e.neurons) {
		if e.neurons[id].Role == RoleMemory && !e.neurons[id].Removed {
			ids = append(ids, id)
		}
	}
	return ids
}

func (e *Engine) AddLink(source, destination string, timeMS int64) error {
	return e.ApplyEvent(Event{
		TimeMS:          timeMS,
		Generation:      e.generation,
		Reward:          true,
		LinkSource:      source,
		LinkDestination: destination,
	})
}

func (e *Engine) addRewardLink(source, destination string, timeMS int64, trigger string) error {
	pair := linkPair{source: source, destination: destination}
	if err := e.growthPermissionError(); err != nil {
		return e.rejectLink(pair, timeMS, trigger, err)
	}
	if e.firingStopped {
		return e.rejectLink(pair, timeMS, trigger, ErrFiringStop)
	}
	if !e.eligibleSource(source) || !e.eligibleDestination(destination) {
		return e.rejectLink(pair, timeMS, trigger, ErrInvalidEndpoint)
	}
	sourceNeuron, sourceOK := e.neurons[source]
	destinationNeuron, destinationOK := e.neurons[destination]
	if !sourceOK || !destinationOK || sourceNeuron.Removed || destinationNeuron.Removed || sourceNeuron.Role != RoleMemory || (destinationNeuron.Role != RoleMemoryOutput && destinationNeuron.Role != RoleExternal) {
		return e.rejectLink(pair, timeMS, trigger, ErrInvalidEndpoint)
	}
	if !e.activeInRange(source, timeMS-ActivityWindowMS, timeMS) || !e.activeInRange(destination, timeMS-ActivityWindowMS, timeMS) {
		return e.rejectLink(pair, timeMS, trigger, ErrActivity)
	}
	if _, exists := e.pairLinks[pair]; exists {
		return e.rejectLink(pair, timeMS, trigger, ErrDuplicateLink)
	}
	deltas := map[string]int{source: 1, destination: 1}
	if err := e.checkLinkCaps(deltas, 1); err != nil {
		return e.rejectLink(pair, timeMS, trigger, err)
	}
	e.commitLink(source, destination, timeMS, "reward_triggered", trigger+":both_active_300ms;caps_8_4096")
	return nil
}

func (e *Engine) eligibleSource(id string) bool {
	if len(e.eligibleSources) == 0 {
		neuron, ok := e.neurons[id]
		return ok && neuron.Role == RoleMemory
	}
	return e.eligibleSourceSet[id]
}

func (e *Engine) eligibleDestination(id string) bool {
	return e.eligibleDestinationSet[id]
}

func (e *Engine) AddNeuron(timeMS int64) error {
	return e.ApplyEvent(Event{TimeMS: timeMS, Generation: e.generation, Reward: true, NeuronRequest: true})
}

func (e *Engine) addNeuron(timeMS int64, trigger string) error {
	if e.control == ControlGrowthOff {
		return e.rejectNeuron("", timeMS, trigger, ErrGrowthDisabled)
	}
	if e.arm != ArmGrower {
		return e.rejectNeuron("", timeMS, trigger, ErrArmNotAllowed)
	}
	if e.firingStopped {
		return e.rejectNeuron("", timeMS, trigger, ErrFiringStop)
	}
	if e.anyMemoryActive(timeMS) {
		return e.rejectNeuron("", timeMS, trigger, ErrActivity)
	}
	if err := e.checkNeuronCaps(1); err != nil {
		return e.rejectNeuron("", timeMS, trigger, err)
	}
	if len(e.smellInputs) < NeuronSmellInputs || len(e.eligibleDestinations) < NeuronOutputs {
		return e.rejectNeuron("", timeMS, trigger, fmt.Errorf("%w: neuron initialization needs %d smells and %d outputs", ErrInvalidFixture, NeuronSmellInputs, NeuronOutputs))
	}
	id, err := e.chooseNeuronSlot()
	if err != nil {
		return e.rejectNeuron("", timeMS, trigger, err)
	}
	smells, err := e.chooseDistinct(e.smellInputs, NeuronSmellInputs)
	if err != nil {
		return e.rejectNeuron(id, timeMS, trigger, err)
	}
	outputs, err := e.chooseDistinct(e.eligibleDestinations, NeuronOutputs)
	if err != nil {
		return e.rejectNeuron(id, timeMS, trigger, err)
	}
	pairs := make([]linkPair, 0, NeuronInitializationLinks)
	deltas := make(map[string]int)
	for _, smell := range smells {
		pairs = append(pairs, linkPair{source: smell, destination: id})
		deltas[smell]++
		deltas[id]++
	}
	for _, output := range outputs {
		pairs = append(pairs, linkPair{source: id, destination: output})
		deltas[id]++
		deltas[output]++
	}
	for _, pair := range pairs {
		if _, exists := e.pairLinks[pair]; exists {
			return e.rejectNeuron(id, timeMS, trigger, ErrDuplicateLink)
		}
	}
	if err := e.checkLinkCaps(deltas, len(pairs)); err != nil {
		return e.rejectNeuron(id, timeMS, trigger, err)
	}
	e.commitNeuron(id, timeMS, trigger)
	for _, pair := range pairs {
		e.commitLink(pair.source, pair.destination, timeMS, "neuron_initialization", trigger+":no_memory_activity_300ms;caps_8_4096_625")
	}
	return nil
}

func (e *Engine) chooseNeuronSlot() (string, error) {
	var available []string
	for _, id := range e.spareNeurons {
		if _, exists := e.neurons[id]; !exists {
			available = append(available, id)
		}
	}
	if len(available) == 0 {
		return "", ErrNoNeuronSlot
	}
	if e.control == ControlRandomGrower {
		index, err := e.randomIndex(len(available))
		if err != nil {
			return "", err
		}
		return available[index], nil
	}
	return available[0], nil
}

func (e *Engine) chooseDistinct(values []string, count int) ([]string, error) {
	if len(values) < count {
		return nil, fmt.Errorf("%w: not enough choices", ErrInvalidFixture)
	}
	pool := cloneStrings(values)
	result := make([]string, 0, count)
	for len(result) < count {
		index, err := e.randomIndex(len(pool))
		if err != nil {
			return nil, err
		}
		result = append(result, pool[index])
		pool = append(pool[:index], pool[index+1:]...)
	}
	return result, nil
}

func (e *Engine) randomIndex(length int) (int, error) {
	if length <= 0 {
		return 0, fmt.Errorf("%w: empty choice", ErrInvalidRandom)
	}
	index := e.random.Intn(length)
	if index < 0 || index >= length {
		return 0, fmt.Errorf("%w: Intn(%d) returned %d", ErrInvalidRandom, length, index)
	}
	return index, nil
}

func (e *Engine) canGrowLinks() bool {
	return e.control != ControlGrowthOff && (e.arm == ArmRewirer || e.arm == ArmGrower)
}

func (e *Engine) growthPermissionError() error {
	if e.control == ControlGrowthOff {
		return ErrGrowthDisabled
	}
	if e.arm != ArmRewirer && e.arm != ArmGrower {
		return ErrArmNotAllowed
	}
	return nil
}

func (e *Engine) checkLinkCaps(deltas map[string]int, amount int) error {
	if e.firingStopped {
		return ErrFiringStop
	}
	if e.lifetimeLinks+amount > MaxTotalNewLinks || e.presentLinks+amount > MaxTotalNewLinks {
		return fmt.Errorf("%w: total new links would exceed %d", ErrCap, MaxTotalNewLinks)
	}
	if e.budget != nil && e.lifetimeLinks+amount > e.budget.Links {
		return fmt.Errorf("%w: link budget %d", ErrBudget, e.budget.Links)
	}
	for _, id := range sortedKeys(deltas) {
		if e.perCellNew[id]+deltas[id] > MaxNewLinksPerCell {
			return fmt.Errorf("%w: %s would exceed %d new links", ErrCap, id, MaxNewLinksPerCell)
		}
	}
	return nil
}

func (e *Engine) checkNeuronCaps(amount int) error {
	if e.firingStopped {
		return ErrFiringStop
	}
	if e.lifetimeNeurons+amount > MaxGrownNeurons || e.presentNeurons+amount > MaxGrownNeurons {
		return fmt.Errorf("%w: grown neurons would exceed %d", ErrCap, MaxGrownNeurons)
	}
	if e.budget != nil && e.lifetimeNeurons+amount > e.budget.Neurons {
		return fmt.Errorf("%w: neuron budget %d", ErrBudget, e.budget.Neurons)
	}
	return nil
}

func (e *Engine) commitNeuron(id string, timeMS int64, trigger string) {
	sequence := e.nextSequence + 1
	neuron := &Neuron{ID: id, Role: RoleMemory, Origin: OriginGrown, CreatedAtMS: timeMS, CreationSequence: sequence}
	e.neurons[id] = neuron
	e.lifetimeNeurons++
	e.presentNeurons++
	e.appendAudit(AuditRecord{
		TimeMS:           timeMS,
		Generation:       e.generation,
		EventType:        AuditNeuronAdded,
		Reason:           "no_memory_activity",
		Trigger:          trigger + ":no_memory_activity_300ms;caps_8_4096_625",
		NeuronID:         id,
		Origin:           OriginGrown,
		InitialStrength:  StrengthValue{NotApplicable: true},
		Strength:         StrengthValue{NotApplicable: true},
		CreationID:       id,
		CreationSequence: sequence,
	})
}

func (e *Engine) commitLink(source, destination string, timeMS int64, reason, trigger string) {
	e.nextLinkID++
	id := fmt.Sprintf("grown-link-%06d", e.nextLinkID)
	sequence := e.nextSequence + 1
	link := &Link{
		ID:               id,
		Source:           source,
		Destination:      destination,
		Strength:         InitialLinkStrength,
		InitialStrength:  InitialLinkStrength,
		Origin:           OriginGrown,
		Learnable:        true,
		CreatedAtMS:      timeMS,
		CreationSequence: sequence,
	}
	e.links[id] = link
	e.pairLinks[linkPair{source: source, destination: destination}] = link
	e.perCellNew[source]++
	e.perCellNew[destination]++
	e.lifetimeLinks++
	e.presentLinks++
	if reason == "neuron_initialization" {
		e.initializationLinks++
	}
	e.appendAudit(AuditRecord{
		TimeMS:           timeMS,
		Generation:       e.generation,
		EventType:        AuditLinkAdded,
		Reason:           reason,
		Trigger:          trigger,
		Source:           source,
		Destination:      destination,
		Origin:           OriginGrown,
		InitialStrength:  StrengthValue{Value: InitialLinkStrength},
		Strength:         StrengthValue{Value: InitialLinkStrength},
		CreationID:       id,
		CreationSequence: sequence,
	})
}

func (e *Engine) LearnLink(id string, delta int) error {
	link, ok := e.links[id]
	if !ok || link.Removed || link.Disabled || !link.Learnable {
		return fmt.Errorf("%w: link %q is not an active learnable link", ErrInvalidOperation, id)
	}
	current := int64(link.Strength)
	change := int64(delta)
	strength := current + change
	if (change > 0 && strength < current) || (change < 0 && strength > current) || strength < 0 || int64(int(strength)) != strength {
		return fmt.Errorf("%w: strength %d is not a nonnegative integer strength", ErrInvalidOperation, strength)
	}
	link.Strength = int(strength)
	return nil
}

func (e *Engine) prune(timeMS int64) {
	if e.arm == ArmLearner || e.control == ControlGrowthOff {
		return
	}
	for _, id := range sortedKeys(e.links) {
		link := e.links[id]
		if link.Origin != OriginGrown || link.Removed || timeMS-link.CreatedAtMS < LinkMinimumAgeMS {
			continue
		}
		if !e.hasQualifyingUse(link.Source, link.Destination, timeMS) {
			e.removeLink(link, timeMS, "unused_grown_link", "unused_grown_link:min_age_2000ms;use_window_2000ms;checkpoint_500ms")
		}
	}
	for _, id := range sortedKeys(e.neurons) {
		neuron := e.neurons[id]
		if neuron.Origin != OriginGrown || neuron.Removed || timeMS-neuron.CreatedAtMS < NeuronMinimumAgeMS || e.hasSpikesInTrailingWindow(id, timeMS) {
			continue
		}
		used := false
		for _, linkID := range sortedKeys(e.links) {
			link := e.links[linkID]
			if !link.Removed && link.Origin == OriginGrown && link.Source == id && e.hasQualifyingUse(link.Source, link.Destination, timeMS) {
				used = true
				break
			}
		}
		if !used {
			e.removeNeuron(neuron, timeMS)
		}
	}
}

func (e *Engine) hasQualifyingUse(source, destination string, timeMS int64) bool {
	lower := timeMS - UseWindowMS
	window := floorWindow(lower)
	for ; window < timeMS; window += FiringWindowMS {
		start := window
		if start < lower {
			start = lower
		}
		end := window + FiringWindowMS
		if end > timeMS {
			end = timeMS
		}
		if e.activeInRange(source, start, end) && e.activeInRange(destination, start, end) {
			return true
		}
	}
	return false
}

func floorWindow(timeMS int64) int64 {
	window := timeMS / FiringWindowMS
	if timeMS < 0 && timeMS%FiringWindowMS != 0 {
		window--
	}
	return window * FiringWindowMS
}

func (e *Engine) removeLink(link *Link, timeMS int64, reason, trigger string) {
	if link.Removed || link.Origin != OriginGrown {
		return
	}
	link.Removed = true
	link.RemovedAtMS = timeMS
	link.RemovalReason = reason
	delete(e.pairLinks, linkPair{source: link.Source, destination: link.Destination})
	e.presentLinks--
	e.perCellNew[link.Source]--
	e.perCellNew[link.Destination]--
	sequence := e.nextSequence + 1
	link.RemovalSequence = sequence
	e.appendAudit(AuditRecord{
		TimeMS:           timeMS,
		Generation:       e.generation,
		EventType:        AuditLinkRemoved,
		Reason:           reason,
		Trigger:          trigger,
		Source:           link.Source,
		Destination:      link.Destination,
		Origin:           link.Origin,
		InitialStrength:  StrengthValue{Value: link.InitialStrength},
		Strength:         StrengthValue{Value: link.Strength},
		CreationID:       link.ID,
		CreationSequence: link.CreationSequence,
	})
}

func (e *Engine) removeNeuron(neuron *Neuron, timeMS int64) {
	if neuron.Removed || neuron.Origin != OriginGrown {
		return
	}
	for _, id := range sortedKeys(e.links) {
		link := e.links[id]
		if !link.Removed && link.Origin == OriginGrown && (link.Source == neuron.ID || link.Destination == neuron.ID) {
			e.removeLink(link, timeMS, "incident_to_removed_grown_neuron", "unused_grown_neuron:min_age_4000ms;zero_spikes_in_trailing_2000ms_window;outgoing_use_window_2000ms")
		}
	}
	neuron.Removed = true
	neuron.RemovedAtMS = timeMS
	neuron.RemovalReason = "unused_grown_neuron"
	e.presentNeurons--
	sequence := e.nextSequence + 1
	neuron.RemovalSequence = sequence
	e.appendAudit(AuditRecord{
		TimeMS:           timeMS,
		Generation:       e.generation,
		EventType:        AuditNeuronRemoved,
		Reason:           "unused_grown_neuron",
		Trigger:          "unused_grown_neuron:min_age_4000ms;zero_spikes_in_trailing_2000ms_window;outgoing_use_window_2000ms;checkpoint_500ms",
		NeuronID:         neuron.ID,
		Origin:           OriginGrown,
		InitialStrength:  StrengthValue{NotApplicable: true},
		Strength:         StrengthValue{NotApplicable: true},
		CreationID:       neuron.ID,
		CreationSequence: neuron.CreationSequence,
	})
}

func (e *Engine) appendAudit(record AuditRecord) {
	e.nextSequence++
	record.Sequence = e.nextSequence
	record.Tick = record.TimeMS / FiringWindowMS
	e.audit = append(e.audit, record)
}

func (e *Engine) rejectLink(pair linkPair, timeMS int64, trigger string, err error) error {
	e.appendAudit(AuditRecord{
		TimeMS:          timeMS,
		Generation:      e.generation,
		EventType:       AuditRejected,
		Reason:          err.Error(),
		Trigger:         trigger,
		Source:          pair.source,
		Destination:     pair.destination,
		Origin:          OriginGrown,
		InitialStrength: StrengthValue{NotApplicable: true},
		Strength:        StrengthValue{NotApplicable: true},
		Operation:       "link_add",
	})
	return err
}

func (e *Engine) rejectNeuron(id string, timeMS int64, trigger string, err error) error {
	e.appendAudit(AuditRecord{
		TimeMS:          timeMS,
		Generation:      e.generation,
		EventType:       AuditRejected,
		Reason:          err.Error(),
		Trigger:         trigger,
		NeuronID:        id,
		Origin:          OriginGrown,
		InitialStrength: StrengthValue{NotApplicable: true},
		Strength:        StrengthValue{NotApplicable: true},
		Operation:       "neuron_add",
	})
	return err
}

func MatchEngines(left, right *Engine, matchNeurons bool) MatchResult {
	if left == nil || right == nil {
		return MatchResult{Reason: "both engines are required"}
	}
	result := MatchResult{Left: left.Totals(), Right: right.Totals()}
	if result.Left.AddedLinks != result.Right.AddedLinks {
		result.Reason = fmt.Sprintf("added link totals differ: %d versus %d, including neuron-initialization links", result.Left.AddedLinks, result.Right.AddedLinks)
		return result
	}
	if matchNeurons && result.Left.AddedNeurons != result.Right.AddedNeurons {
		result.Reason = fmt.Sprintf("added neuron totals differ: %d versus %d", result.Left.AddedNeurons, result.Right.AddedNeurons)
		return result
	}
	result.Complete = true
	return result
}

func CompareFair(rewirer, grower *Engine) MatchResult {
	if rewirer == nil || grower == nil {
		return MatchResult{Reason: "both engines are required"}
	}
	if rewirer.arm != ArmRewirer || grower.arm != ArmGrower || rewirer.control != ControlExperimental || grower.control != ControlExperimental {
		return MatchResult{Reason: "fair comparison requires Rewirer and Grower arms"}
	}
	return MatchEngines(rewirer, grower, false)
}

func CompareRandomControl(experimental, control *Engine, matchNeurons bool) MatchResult {
	if experimental == nil || control == nil {
		return MatchEngines(experimental, control, matchNeurons)
	}
	result := MatchEngines(experimental, control, matchNeurons)
	expectedArm := ArmRewirer
	expectedControl := ControlRandomLinks
	comparison := "random-link"
	if matchNeurons {
		expectedArm = ArmGrower
		expectedControl = ControlRandomGrower
		comparison = "random-Grower"
	}
	if experimental.arm != expectedArm || control.arm != expectedArm {
		result.Complete = false
		result.Reason = fmt.Sprintf("%s comparison requires %s experimental and control arms", comparison, expectedArm)
		return result
	}
	if experimental.control != ControlExperimental || control.control != expectedControl {
		result.Complete = false
		result.Reason = fmt.Sprintf("%s comparison requires ControlExperimental and %s pairing", comparison, expectedControl)
		return result
	}
	if !result.Complete {
		return result
	}
	if result.Left.AddedLinks == 0 || result.Right.AddedLinks == 0 {
		result.Complete = false
		result.Reason = "random-growth comparison requires nonzero added links on both arms"
		return result
	}
	if matchNeurons {
		if result.Left.AddedNeurons == 0 || result.Right.AddedNeurons == 0 {
			result.Complete = false
			result.Reason = "random-Grower comparison requires nonzero added neurons on both arms"
		}
		return result
	}
	if result.Left.AddedNeurons != 0 || result.Right.AddedNeurons != 0 {
		result.Complete = false
		result.Reason = "random-link control must not add neurons"
	}
	return result
}

func CompareGrowthOff(control *Engine) MatchResult {
	if control == nil {
		return MatchResult{Reason: "growth-off engine is required"}
	}
	result := MatchResult{Left: control.Totals(), Right: Totals{}}
	if control.arm != ArmLearner {
		result.Reason = "growth-off control must use the Learner arm"
		return result
	}
	if control.control != ControlGrowthOff {
		result.Reason = "growth-off comparison requires ControlGrowthOff"
		return result
	}
	if result.Left.AddedLinks != 0 || result.Left.AddedNeurons != 0 {
		result.Reason = "growth-off control added links or neurons"
		return result
	}
	result.Complete = true
	return result
}
