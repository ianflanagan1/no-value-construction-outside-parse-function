// Package constdecl declares constants of its own value types, which pass,
// and of another package's, which are reported.
package constdecl

import "example.com/model"

// Level is a value type with iota variants.
type Level int

// The levels.
const (
	LevelLow Level = iota + 1
	LevelMid
	LevelHigh
)

// Top is a constant expression of its own type.
const Top = LevelHigh * 2

// Mode is a value type with string variants.
type Mode string

// The modes.
const (
	ModeFast Mode = "fast"
	ModeSlow      = Mode("slow")
	ModeBoth      = ModeFast + "+" + ModeSlow
)

// The constants of another package's value type.
const (
	FixedPort model.Port = 80                // want `constant converted to value type model.Port`
	OtherPort            = model.Port(81)    // want `conversion to value type model.Port`
	NextPort             = model.DefaultPort + 1 // want `arithmetic on value type model.Port`
)

// Use makes constants of its own value types outside a const declaration.
func Use() {
	var l Level = 3 // want `constant converted to value type constdecl.Level outside its parse function: use a constant of constdecl.Level declared in its package, or give it a parse function`
	_ = Mode("x")  // want `conversion to value type constdecl.Mode`
	_ = LevelHigh + 1 // want `arithmetic on value type constdecl.Level`
	const local Level = 4
	_, _ = l, local
}
