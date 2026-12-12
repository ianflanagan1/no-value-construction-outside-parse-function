// Package arithmetic computes values of value types outside their parse
// functions.
package arithmetic

import "example.com/model"

// Compute computes values of value types.
func Compute(p, q model.Port, h model.Host, l model.Level, n uint) {
	_ = p + 1              // want `arithmetic on value type model.Port makes a value no parse function checked: compute with its underlying type, then get it from model.ParsePort$`
	_ = p + q              // want `arithmetic on value type model.Port`
	_ = (p + 1) * 2        // want `arithmetic on value type model.Port`
	_ = h + ".com"         // want `arithmetic on value type model.Host`
	_ = -p                 // want `arithmetic on value type model.Port`
	_ = +p                 // want `arithmetic on value type model.Port`
	_ = ^l                 // want `arithmetic on value type model.Level`
	_ = p << 1             // want `arithmetic on value type model.Port`
	_ = p &^ q             // want `arithmetic on value type model.Port`
	_ = p % q              // want `arithmetic on value type model.Port`
	_ = model.DefaultPort + 1 // want `arithmetic on value type model.Port`
	var r model.Port = 1 << n // want `arithmetic on value type model.Port`
	_ = n << (p + 1)       // want `arithmetic on value type model.Port`
	p++                    // want `arithmetic on value type model.Port`
	p--                    // want `arithmetic on value type model.Port`
	p += 2                 // want `arithmetic on value type model.Port`
	p |= q                 // want `arithmetic on value type model.Port`
	h += "x"               // want `arithmetic on value type model.Host`
	_, _ = p, r
}

// Pass computes in basic types and compares values, and must pass.
func Pass(p, q model.Port) {
	n := int(p) + 1
	n++
	_ = n
	_ = p == q
	_ = p < q
}
