// Package parsefunction builds values in parse functions: each builds its
// own type every way, and another type's is reported.
package parsefunction

import (
	"errors"
	"reflect"
)

// Port is a value type.
type Port int

// Host is a value type.
type Host string

// Server is a value struct.
type Server struct {
	Host Host
	Port Port
}

// Pair is a generic value struct.
type Pair[A, B any] struct {
	First  A
	Second B
}

func convert[T ~int](n int) T { return T(n) }

// ParsePort builds its own type every way, and must pass.
func ParsePort(n int) (Port, error) {
	if n < 1 {
		return 0, errors.New("too small")
	}
	p := Port(n)
	p++
	p += 1
	q := p*2 - 1
	var r Port = 5
	check := func() Port { return Port(n) + r }
	_ = reflect.TypeOf(p)
	_ = convert[Port](n)
	_ = []Port{1, 2}
	return q + check(), nil
}

// ParseHost builds its own type, and must pass.
func ParseHost(s string) (Host, error) {
	if s == "" {
		return "", errors.New("blank")
	}
	return Host(s) + ".local", nil
}

// parseServer builds its own type, and another type's, which is reported.
func parseServer(host string, port int) (Server, error) {
	p, err := ParsePort(port)
	if err != nil {
		return Server{}, err
	}
	_ = Server{Host: "h", Port: 80} // want `constant converted to value type parsefunction.Host outside its parse function: use a constant of parsefunction.Host declared in its package, or get it from ParseHost$` `constant converted to value type parsefunction.Port`
	_ = p + 1                       // want `arithmetic on value type parsefunction.Port`
	return Server{Host: Host(host), Port: p}, nil // want `conversion to value type parsefunction.Host outside its parse function: get it from ParseHost$`
}

// ParsePair builds its own generic type, and must pass.
func ParsePair[A, B any](a A, b B) (Pair[A, B], error) {
	return Pair[A, B]{First: a, Second: b}, nil
}

// parsePairSwapped isn't a parse function of Pair: its result's type
// arguments aren't its type parameters in order.
func parsePairSwapped[A, B any](a A, b B) (Pair[B, A], error) {
	return Pair[B, A]{First: b, Second: a}, nil // want `literal of value type parsefunction.Pair\[B, A\] outside its parse function`
}

// ParsePortOk isn't a parse function: its second result isn't an error.
func ParsePortOk(n int) (Port, bool) {
	return Port(n), true // want `conversion to value type parsefunction.Port`
}

// Parse is a method, not a parse function.
func (s Server) Parse(n int) (Port, error) {
	return Port(n), nil // want `conversion to value type parsefunction.Port`
}

// parseServerName isn't a parse function of Port.
func parseServerName(n int) (Server, error) {
	return Server{Host: "h", Port: Port(n)}, nil // want `constant converted to value type parsefunction.Host` `conversion to value type parsefunction.Port`
}

var _, _, _ = parseServer, parsePairSwapped[int, string], parseServerName
