// Package foreign builds types that aren't values: other modules',
// the standard library's, records, shells and empty structs. It must pass.
package foreign

import (
	"time"

	"other.org/thirdparty"
)

type row struct {
	Port int `db:"port"`
}

type store struct {
	Conn *int
}

type empty struct{}

// Names is a collection.
type Names []string

// Build builds types that aren't values.
func Build(n int, c *int) {
	_ = thirdparty.Server{Port: 1}
	_ = thirdparty.Port(n)
	_ = time.Duration(n) + time.Second
	_ = row{Port: n}
	_ = store{Conn: c}
	_ = empty{}
	_ = Names{"a"}
	_ = Names([]string{"b"})
	var p thirdparty.Port = 5
	p++
	_ = p
}
