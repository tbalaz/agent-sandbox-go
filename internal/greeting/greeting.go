// Package greeting provides simple greeting strings for the sandbox demo.
package greeting

import "fmt"

// Greeting returns "hello, <name>".
func Greeting(name string) string {
	return fmt.Sprintf("hello, %s", name)
}
