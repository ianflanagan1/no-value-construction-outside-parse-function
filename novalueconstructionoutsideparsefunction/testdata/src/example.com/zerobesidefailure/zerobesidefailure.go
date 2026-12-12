// Package zerobesidefailure returns zero values of value types beside
// failures, which pass, and other values, which are reported.
package zerobesidefailure

import (
	"errors"
	"fmt"

	"example.com/model"
)

// Load returns an empty literal beside a new error.
func Load(fail bool) (model.Server, error) {
	if fail {
		return model.Server{}, errors.New("failed")
	}
	return model.ParseServer("h", 1)
}

// LoadPort returns an untyped 0 beside a wrapped error.
func LoadPort(err error) (model.Port, error) {
	return 0, fmt.Errorf("port: %w", err)
}

// LoadConverted returns a converted 0 beside an error checked to be non-nil.
func LoadConverted(err error) (model.Port, error) {
	if err != nil {
		return model.Port(0), err
	}
	return model.ParsePort(1)
}

// LoadHost returns an empty string beside an error after an early return when it is nil.
func LoadHost(err error) (model.Host, error) {
	if err == nil {
		return model.ParseHost("h")
	}
	return "", err
}

// Find returns an empty literal beside false.
func Find() (model.Server, bool) { return model.Server{}, false }

// Paren returns a parenthesised empty literal beside a sentinel.
func Paren() (model.Server, error) { return (model.Server{}), errMissing }

var errMissing = errors.New("missing")

// Three returns two zero values beside a local variable every value of which is non-nil.
func Three() (model.Server, model.Port, error) {
	err := fmt.Errorf("three")
	return model.Server{}, 0, err
}

// Closure returns a zero value beside an error checked in a switch on it.
func Closure() {
	f := func(err error) (model.Port, error) {
		switch err {
		case nil:
			return model.ParsePort(1)
		default:
			return 0, err
		}
	}
	_ = f
}

// Unchecked returns an empty literal beside an error that may be nil.
func Unchecked(err error) (model.Server, error) {
	return model.Server{}, err // want `literal of value type model.Server outside its parse function: .*a zero value may be returned only beside an error known to be non-nil: test err != nil before this return`
}

// UncheckedPort returns 0 beside a call whose error may be nil.
func UncheckedPort() (model.Port, error) {
	return 0, check() // want `constant converted to value type model.Port outside its parse function: .*a zero value may be returned only beside an error known to be non-nil: assign it to a variable`
}

// UncheckedConverted returns a converted 0 beside an error checked to be nil.
func UncheckedConverted(err error) (model.Port, error) {
	if err == nil {
		return model.Port(0), err // want `conversion to value type model.Port outside its parse function: .*a zero value may be returned only beside an error known to be non-nil`
	}
	return model.ParsePort(1)
}

// UncheckedJoin returns an empty string beside errors.Join, which may be nil.
func UncheckedJoin(err error) (model.Host, error) {
	return "", errors.Join(err) // want `constant converted to value type model.Host outside its parse function: .*a zero value may be returned only beside an error known to be non-nil`
}

func check() error { return nil }

// Success returns an empty literal beside a nil error.
func Success() (model.Server, error) {
	return model.Server{}, nil // want `literal of value type model.Server outside its parse function`
}

// SuccessPort returns 0 beside a nil error.
func SuccessPort() (model.Port, error) {
	return 0, nil // want `constant converted to value type model.Port`
}

// Found returns 0 beside a true ok.
func Found() (model.Port, bool) {
	return 0, true // want `constant converted to value type model.Port`
}

// NonZero returns a constant that isn't zero beside an error.
func NonZero(err error) (model.Port, error) {
	return 1, err // want `constant converted to value type model.Port`
}

// Filled returns a literal that isn't empty beside an error.
func Filled(h model.Host, p model.Port, err error) (model.Server, error) {
	return model.Server{Host: h, Port: p}, err // want `literal of value type model.Server outside its parse function`
}

// Last returns a zero value as the last result.
func Last() (error, model.Port) {
	return nil, 0 // want `constant converted to value type model.Port`
}
