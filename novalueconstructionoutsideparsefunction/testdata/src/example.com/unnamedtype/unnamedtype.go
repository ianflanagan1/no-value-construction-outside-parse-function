// Package unnamedtype gives values of unnamed struct and array types to
// value types. Go assigns one to a named type with the same underlying type
// with no conversion written.
package unnamedtype

import (
	"errors"

	"example.com/model"
)

// holder is a shell that holds values.
type holder struct {
	Next   *holder
	Server model.Server
	Digits model.Digits
}

// span is a value type of this package, with a rule its fields' types
// don't carry.
type span struct {
	Lo int
	Hi int
}

// parseSpan may give its own type an unnamed struct.
func parseSpan(lo, hi int) (span, error) {
	if lo > hi {
		return span{}, errors.New("lo above hi")
	}
	var s span = struct {
		Lo int
		Hi int
	}{Lo: lo, Hi: hi}
	return s, nil
}

var packageLevel model.Digits = [3]int{9, 9, 99} // want `value of type \[3\]int converted to value type model.Digits outside its parse function: get it from model.ParseDigits$`

func useServer(model.Server) {}

func useDigits(...model.Digits) {}

func same[T any](a, b T) {}

func unnamedDigits() ([3]int, error) {
	return [3]int{1, 2, 3}, nil
}

func returned(digits [3]int) (model.Digits, error) {
	return digits, nil // want `value of type \[3\]int converted to value type model.Digits`
}

func forwarded() (model.Digits, error) {
	return unnamedDigits() // want `value of type \[3\]int converted to value type model.Digits`
}

// Make gives unnamed structs and arrays to value types.
func Make(h model.Host, p model.Port, lo, hi int) {
	unnamed := struct {
		Host model.Host
		Port model.Port
	}{Host: h, Port: p}
	digits := [3]int{9, 9, 99}

	var s model.Server = unnamed // want `value of type struct\{Host model.Host; Port model.Port\} converted to value type model.Server outside its parse function: get it from model.ParseServer$`
	s = unnamed                  // want `converted to value type model.Server`
	var d model.Digits = digits  // want `converted to value type model.Digits`
	var err error
	d, err = unnamedDigits() // want `converted to value type model.Digits`
	byText := map[string][3]int{}
	var ok bool
	d, ok = byText["a"] // want `converted to value type model.Digits`

	useServer(unnamed)                        // want `converted to value type model.Server`
	useDigits(d, digits)                      // want `converted to value type model.Digits`
	same(d, digits)                           // want `converted to value type model.Digits`
	_ = append([]model.Digits{}, digits)      // want `converted to value type model.Digits`
	_ = func() model.Digits { return digits } // want `converted to value type model.Digits`

	_ = []model.Server{s, unnamed}                             // want `converted to value type model.Server`
	_ = [2]model.Digits{1: digits, 0: d}                       // want `converted to value type model.Digits`
	_ = []model.Digits{[3]int{1, 2, 3}}                        // want `converted to value type model.Digits`
	_ = holder{Next: nil, Server: unnamed, Digits: d}          // want `converted to value type model.Server`
	_ = holder{nil, s, digits}                                 // want `converted to value type model.Digits`
	byDigits := map[model.Digits]model.Server{digits: unnamed} // want `converted to value type model.Digits` `converted to value type model.Server`
	_ = byDigits[digits]                                       // want `converted to value type model.Digits`
	byDigits[d] = unnamed                                      // want `converted to value type model.Server`

	servers := make(chan model.Server, 1)
	servers <- unnamed // want `converted to value type model.Server`

	for _, d = range [][3]int{digits} { // want `converted to value type model.Digits`
	}
	for d = range map[[3]int]bool{digits: true} { // want `converted to value type model.Digits`
	}
	for d = range func(yield func([3]int) bool) {} { // want `converted to value type model.Digits`
	}

	use := useServer
	use(unnamed)                  // want `converted to value type model.Server`
	same[model.Digits](d, digits) // want `converted to value type model.Digits`

	var sp span = struct { // want `value of type struct\{Lo int; Hi int\} converted to value type unnamedtype.span outside its parse function: get it from parseSpan$`
		Lo int
		Hi int
	}{Lo: hi, Hi: lo}

	_, _, _, _, _ = s, err, ok, sp, packageLevel
}

// Pass gives each value type a value of its own type, takes values out into
// unnamed types and compares with them, and must pass.
func Pass(s model.Server, d model.Digits) (model.Server, error) {
	unnamed := struct {
		Host model.Host
		Port model.Port
	}{Host: s.Host, Port: s.Port}

	var s2 model.Server = s
	s2 = s
	useServer(s2)
	useDigits(d, d)
	same(d, d)
	_ = []model.Server{s, s2}
	_ = holder{Next: nil, Server: s, Digits: d}
	_ = map[model.Digits]model.Server{d: s}[d]

	var out struct {
		Host model.Host
		Port model.Port
	} = s
	var plain [3]int = d
	_ = s == unnamed
	_ = d == [3]int{1, 2, 3}
	var names model.Names = []string{"a"}
	for _, d = range []model.Digits{d} {
	}

	_, _, _ = out, plain, names
	if _, err := parseSpan(1, 2); err != nil {
		return model.Server{}, err
	}
	return s, nil
}
