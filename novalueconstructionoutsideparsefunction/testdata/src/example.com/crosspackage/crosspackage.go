// Package crosspackage builds a value of another package whose only parse
// function is unexported, so it knows the type is a value only from the
// fact struct-roles exports.
package crosspackage

import (
	"time"

	"example.com/model"
)

// Build builds the value.
func Build() {
	_ = model.Timeout{Wait: time.Second} // want `literal of value type model.Timeout outside its parse function: get it from a function of package model that calls its parse function$`
}
