// Package model declares the value types the fixtures build, each with its
// parse function. It isn't checked itself.
package model

import (
	"errors"
	"time"
)

// Host is a non-blank host name.
type Host string

// Port is a TCP port.
type Port int

// Enabled is whether something is on.
type Enabled bool

// LogLevel is a level of logging.
type LogLevel string

// The log levels.
const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
)

// Level is a numbered level.
type Level int

// The levels.
const (
	LevelLow Level = iota + 1
	LevelHigh
)

// DefaultPort is a typed constant.
const DefaultPort Port = 8080

// OtherPort is a typed constant made by a conversion.
const OtherPort = Port(8081)

// Digits is a value array type.
type Digits [3]int

// Server is a value struct.
type Server struct {
	Host Host
	Port Port
}

// Timeout is a value only because it has a parse function, which is
// unexported: its field is a shell marker.
type Timeout struct {
	Wait time.Duration
}

// Pair is a generic value struct.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Names is a collection, not a value type.
type Names []string

// ParseHost parses a host.
func ParseHost(s string) (Host, error) {
	if s == "" {
		return "", errors.New("blank")
	}
	return Host(s), nil
}

// ParsePort parses a port.
func ParsePort(n int) (Port, error) {
	if n < 1 || n > 65535 {
		return 0, errors.New("out of range")
	}
	return Port(n), nil
}

// ParseLevel parses a level.
func ParseLevel(n int) (Level, error) {
	if n < 1 || n > 2 {
		return 0, errors.New("out of range")
	}
	return Level(n), nil
}

// ParseServer parses a server.
func ParseServer(host string, port int) (Server, error) {
	h, err := ParseHost(host)
	if err != nil {
		return Server{}, err
	}
	p, err := ParsePort(port)
	if err != nil {
		return Server{}, err
	}
	return Server{Host: h, Port: p}, nil
}

// ParseDigits parses digits.
func ParseDigits(a, b, c int) (Digits, error) {
	return Digits{a, b, c}, nil
}

// ParsePair parses a pair.
func ParsePair[A, B any](a A, b B) (Pair[A, B], error) {
	return Pair[A, B]{First: a, Second: b}, nil
}

// DefaultTimeout gives the default timeout.
func DefaultTimeout() (Timeout, error) {
	return parseTimeout(time.Second)
}

func parseTimeout(d time.Duration) (Timeout, error) {
	if d <= 0 {
		return Timeout{}, errors.New("not positive")
	}
	return Timeout{Wait: d}, nil
}
