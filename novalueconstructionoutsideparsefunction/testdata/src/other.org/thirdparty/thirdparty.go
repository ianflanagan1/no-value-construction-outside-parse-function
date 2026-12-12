// Package thirdparty declares types in another module, which the fixtures build freely.
package thirdparty

// Port is a named int.
type Port int

// Server is a struct.
type Server struct{ Port Port }
