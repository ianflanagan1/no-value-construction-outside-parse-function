// Package typeargument instantiates generic code that can convert to its
// type arguments with types that hold values.
package typeargument

import (
	"cmp"
	"slices"

	"example.com/model"
)

func convert[T ~int](n int) T { return T(n) }

func exact[T model.Port | int](n int) T { return T(n) }

func first[S ~[]E, E any](s S) E { return s[0] }

func ordered[T cmp.Ordered](a, b T) bool { return a < b }

func anything[T any](t T) T { return t }

func equal[T comparable](a, b T) bool { return a == b }

type box[T ~int] struct{ V T }

type alias[T ~int] = box[T]

type texter interface{ Text() string }

func text[T texter](t T) string { return t.Text() }

type label struct{ Name string }

func (l label) Text() string { return l.Name }

// Use instantiates generic code that can convert with types that hold
// values.
func Use(p model.Port, ports []model.Port, byName map[string]model.Port) {
	_ = convert[model.Port](1) // want `type argument model.Port is a value type, and the constraint of convert's type parameter T has a type term, so generic code can convert to it or compute with it: use a function whose constraint has only methods, or write the code for the type$`
	_ = exact[model.Port](1)   // want `type argument model.Port is a value type`
	_ = ordered(p, p)          // want `type argument model.Port is a value type, and the constraint of ordered's type parameter T`
	slices.Sort(ports)         // want `type argument model.Port is a value type`
	_ = byName
	var b box[model.Port]   // want `type argument model.Port is a value type, and the constraint of box's type parameter T`
	var a alias[model.Port] // want `type argument model.Port is a value type, and the constraint of alias's type parameter T`
	_, _ = b, a
}

// Collections instantiates generic code whose type term covers only a
// collection of values. Converting to S can't make a value: Go converts
// []int to no []model.Port, so this must pass.
func Collections(ports []model.Port) {
	_ = first(ports)
	_ = slices.Contains(ports, ports[0])
	_ = slices.Clone(ports)
}

// Pass instantiates generic code that can't convert to its type
// arguments, or with types that hold no value, and must pass.
func Pass(p model.Port, n int, s []int, l label) {
	_ = anything(p)
	_ = equal(p, p)
	_ = text(l)
	_ = convert[int](n)
	slices.Sort(s)
	_ = cmp.Compare(n, n)
}
