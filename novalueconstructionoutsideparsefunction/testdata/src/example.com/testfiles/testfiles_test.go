package testfiles

import (
	"testing"

	"example.com/model"
)

// parsePortForTest is named and typed as a parse function, but a test file's
// doesn't count.
func parsePortForTest(n int) (Port, error) {
	return Port(n), nil // want `conversion to value type testfiles.Port outside its parse function: get it from ParsePort$`
}

func TestSomething(t *testing.T) {
	_ = model.Server{Host: "h", Port: 1} // want `literal of value type model.Server` `constant converted to value type model.Host` `constant converted to value type model.Port`
	_ = Port(1)                          // want `conversion to value type testfiles.Port`
	_ = parsePortForTest
}
