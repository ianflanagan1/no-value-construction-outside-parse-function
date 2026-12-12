// Package testfiles has a test file that builds values.
package testfiles

import "errors"

// Port is a value type.
type Port int

// ParsePort parses a port.
func ParsePort(n int) (Port, error) {
	if n < 1 {
		return 0, errors.New("too small")
	}
	return Port(n), nil
}
