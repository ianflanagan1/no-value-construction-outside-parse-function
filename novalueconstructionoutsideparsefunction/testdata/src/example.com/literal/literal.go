// Package literal builds literals of value types outside their parse
// functions.
package literal

import "example.com/model"

// local is a value by its shape, with no parse function.
type local struct {
	Port model.Port
}

// Build builds literals of value types.
func Build(s model.Server, h model.Host, p model.Port) {
	_ = model.Server{Host: h, Port: p}                     // want `literal of value type model.Server outside its parse function: get it from model.ParseServer$`
	_ = &model.Server{Host: h, Port: p}                    // want `literal of value type model.Server outside its parse function`
	_ = []model.Server{{Host: h, Port: p}}                 // want `literal of value type model.Server outside its parse function`
	_ = map[string]model.Server{"a": {Host: h, Port: p}}   // want `literal of value type model.Server outside its parse function`
	_ = []*model.Server{{Host: h, Port: p}}                // want `literal of value type model.Server outside its parse function`
	_ = model.Digits{1, 2, 3}                              // want `literal of value type model.Digits outside its parse function: get it from model.ParseDigits$`
	_ = model.Pair[model.Host, model.Port]{First: h, Second: p} // want `literal of value type model.Pair\[model.Host, model.Port\] outside its parse function: get it from model.ParsePair$`
	_ = local{Port: p}                                     // want `literal of value type literal.local outside its parse function: give it a parse function, Parse… or parse…, returning \(literal.local, error\), and get it from that$`
	_ = s
}

// Pass builds literals of types that aren't values, holding values that
// came from elsewhere, and must pass.
func Pass(s model.Server) {
	_ = []model.Server{s}
	_ = map[string]model.Server{"a": s}
	_ = [1]model.Server{s}
	_ = model.Names{"a"}
	_ = struct{ S model.Server }{S: s}
}
