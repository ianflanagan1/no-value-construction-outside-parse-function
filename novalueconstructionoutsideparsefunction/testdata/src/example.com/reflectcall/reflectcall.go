// Package reflectcall gives reflect values and types that hold values.
package reflectcall

import (
	"reflect"

	"example.com/model"
)

// Reflect gives reflect values that hold values.
func Reflect(s model.Server, ports []model.Port, v reflect.Value) {
	_ = reflect.TypeOf(s)               // want `reflect.TypeOf is given model.Server, which holds a value reflect can make without its parse function: read the value's fields instead of reflecting on it$`
	_ = reflect.ValueOf(ports)          // want `reflect.ValueOf is given \[\]model.Port, which holds a value`
	_ = reflect.TypeFor[model.Server]() // want `reflect.TypeFor is given type argument model.Server, which holds a value`
	_ = reflect.DeepEqual(s, s)         // want `reflect.DeepEqual is given model.Server` `reflect.DeepEqual is given model.Server`
	v.Set(reflect.ValueOf(s))           // want `reflect.ValueOf is given model.Server`
}

// Pass gives reflect values that hold no value, and must pass.
func Pass(n int, v reflect.Value) {
	_ = reflect.TypeOf(n)
	_ = reflect.TypeFor[string]()
	_ = v.Int()
}
