// Package literalhelper declares functions that can't fail and only fill a
// literal of a value type.
package literalhelper

import (
	"errors"

	"example.com/model"
)

// Port is a value type.
type Port int

// Server is a value struct.
type Server struct {
	Name string
	Port Port
}

type record struct {
	Name string `json:"name"`
}

func parsePort(n int) (Port, error) {
	if n < 1 {
		return 0, errors.New("too small")
	}
	return Port(n), nil
}

// ParseServer parses a server.
func ParseServer(name string, port int) (Server, error) {
	p, err := parsePort(port)
	if err != nil {
		return Server{}, err
	}
	return Server{Name: name, Port: p}, nil
}

func newServer(name string, p Port) Server { // want `newServer can't fail and only fills a literal of value type literalhelper.Server: delete it, and write the literal in a parse function of literalhelper.Server from the values it parsed$`
	return Server{Name: name, Port: p}
}

func newServerPointer(name string, p Port) *Server { // want `newServerPointer can't fail and only fills a literal of value type literalhelper.Server`
	return &Server{Name: name, Port: p}
}

func (s Server) withPort(p Port) Server { // want `withPort can't fail and only fills a literal of value type literalhelper.Server`
	return (Server{Name: s.Name, Port: p})
}

func newModelServer(h model.Host, p model.Port) model.Server { // want `newModelServer can't fail and only fills a literal of value type model.Server`
	return model.Server{Host: h, Port: p}
}

// renamed does more than fill a literal: its literal is reported as one.
func renamed(s Server, name string) Server {
	if name == "" {
		return s
	}
	return Server{Name: name, Port: s.Port} // want `literal of value type literalhelper.Server outside its parse function: get it from ParseServer$`
}

// newRecord fills a literal of a type that isn't a value, and passes.
func newRecord(name string) record {
	return record{Name: name}
}

var _, _, _, _, _ = newServer, newServerPointer, newModelServer, renamed, newRecord
