// Package tomlconfig stands for github.com/ianflanagan1/tomlconfig, in another
// module: a config file's data, read a key at a time.
package tomlconfig

import "fmt"

// Data is a table of a config file.
type Data struct {
	Values map[string]any
}

// Table returns the table at key.
func (d Data) Table(key string) (Data, error) {
	v, ok := d.Values[key].(map[string]any)
	if !ok {
		return Data{}, fmt.Errorf("%s: not a table", key)
	}
	return Data{Values: v}, nil
}

// String returns the string at key.
func (d Data) String(key string) (string, error) {
	v, ok := d.Values[key].(string)
	if !ok {
		return "", fmt.Errorf("%s: not a string", key)
	}
	return v, nil
}

// Int returns the integer at key.
func (d Data) Int(key string) (int, error) {
	v, ok := d.Values[key].(int)
	if !ok {
		return 0, fmt.Errorf("%s: not an integer", key)
	}
	return v, nil
}

// ParseKey reads the value at key and parses it.
func ParseKey[R, T any](d Data, key string, read func(Data, string) (R, error), parse func(R) (T, error)) (T, error) {
	var zero T
	value, err := read(d, key)
	if err != nil {
		return zero, err
	}
	return parse(value)
}

// Load reads the file at path and parses it.
func Load[T any](path string, parse func(Data) (T, error)) (T, error) {
	return parse(Data{Values: map[string]any{"path": path}})
}
