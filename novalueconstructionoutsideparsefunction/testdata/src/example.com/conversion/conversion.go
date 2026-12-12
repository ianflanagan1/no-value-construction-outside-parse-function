// Package conversion converts to value types outside their parse functions.
package conversion

import "example.com/model"

// wire is a value by its shape, with no parse function.
type wire struct {
	Host model.Host
	Port model.Port
}

// Convert converts to value types.
func Convert(n int, s string, w wire, l model.Level) {
	_ = model.Port(n)      // want `conversion to value type model.Port outside its parse function: get it from model.ParsePort$`
	_ = (model.Port)(n)    // want `conversion to value type model.Port outside its parse function`
	_ = model.Host(s)      // want `conversion to value type model.Host outside its parse function: get it from model.ParseHost$`
	_ = model.Port(l)      // want `conversion to value type model.Port outside its parse function`
	_ = model.Server(w)    // want `conversion to value type model.Server outside its parse function`
	_ = model.Port(8080)   // want `conversion to value type model.Port outside its parse function`
	_ = model.Enabled(n > 0) // want `conversion to value type model.Enabled outside its parse function: get it from a function of package model that calls its parse function$`
}

// Pass converts values to types that aren't values, and must pass.
func Pass(p model.Port, h model.Host) {
	_ = int(p)
	_ = string(h)
	_ = []byte(h)
	_ = model.Names([]string{"a"})
}
