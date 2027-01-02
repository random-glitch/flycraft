// Package senses turns nearby Minecraft blocks and entities into independent sensory signals.
package senses

type World interface {
	State(x, y, z int) (state int, ok bool)
}

type RevisionedWorld interface {
	World
	Revision() uint64
}

type Entity struct {
	ID       int64
	Kind     string
	Position [3]float64
	Item     string
}

type Input struct {
	Feet      [3]float64
	EyeHeight float64
	Yaw       float64
	Entities  []Entity
}

type Kind uint8

const (
	Wood Kind = iota
	Food
	Stone
	Coal
	Iron
	Diamond
	UsefulItem
	Danger
	Hazard
	KindCount
)

var kindNames = [KindCount]string{
	"wood", "food", "stone", "coal", "iron", "diamond",
	"dropped useful item", "danger", "hazard",
}

func (k Kind) String() string {
	if k < 0 || k >= KindCount {
		return "unknown"
	}
	return kindNames[k]
}

type Signal struct {
	Sight   float64
	Smell   float64
	Looming float64
	Touch   bool
}

// Thing is a display-only row. The brain must never be fed from it.
// Its float32 position keeps the display list small; measurements and sensory signals remain float64.
type Thing struct {
	Position     [3]float32
	Kind         Kind
	Distance     float64
	Angle        float64
	ClosingSpeed float64
}

type Reading struct {
	Left   [KindCount]Signal
	Right  [KindCount]Signal
	Things []Thing
}

type Sensor struct {
	cache       blockCache
	history     map[int64][3]float64
	nextHistory map[int64][3]float64
	previousEye [3]float64
	haveEye     bool
	things      []Thing
	sums        [KindCount][2]accumulator
	touches     [KindCount][2]bool
}

func New() *Sensor { return &Sensor{} }
