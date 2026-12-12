// Package untypedconstant gives untyped constants to value types outside
// their parse functions.
package untypedconstant

import "example.com/model"

const defaultPort = 8080

const on = true

func usePort(model.Port) {}

func useEnabled(model.Enabled) {}

func port() (model.Port, error) {
	return 5, nil // want `constant converted to value type model.Port outside its parse function: use a constant of model.Port declared in its package, or get it from model.ParsePort$`
}

// Make converts untyped constants to value types.
func Make(h model.Host) {
	var p model.Port = 99999           // want `constant converted to value type model.Port`
	usePort(99999)                     // want `constant converted to value type model.Port`
	usePort(defaultPort)               // want `constant converted to value type model.Port`
	usePort(1 + 2)                     // want `constant converted to value type model.Port`
	usePort(-1)                        // want `constant converted to value type model.Port`
	usePort((7))                       // want `constant converted to value type model.Port`
	useEnabled(true)                   // want `constant converted to value type model.Enabled`
	useEnabled(on)                     // want `constant converted to value type model.Enabled`
	_ = []model.Port{1, 2}             // want `constant converted to value type model.Port` `constant converted to value type model.Port`
	_ = model.Server{Host: h, Port: 80} // want `literal of value type model.Server` `constant converted to value type model.Port`
	p = 7                              // want `constant converted to value type model.Port`
	var l model.LogLevel = "debug"     // want `constant converted to value type model.LogLevel`
	_, _, _ = p, l, port
}

// Pass compares value types with untyped constants and uses typed
// constants, and must pass.
func Pass(p model.Port, l model.LogLevel) {
	_ = p == 80
	_ = 80 != p
	_ = p < 1 || p >= 65535
	_ = (p) > (2)
	_ = p <= 1+2
	_ = p == defaultPort
	switch p {
	case 80, 443:
	}
	switch {
	case p == 1:
	}
	usePort(model.DefaultPort)
	usePort(model.OtherPort)
	_ = l == model.LogLevelDebug
	_ = model.LevelHigh
}
