// Package errors provides a shim for solod.dev/so/errors used during Go testing.
// When `so translate` runs, it uses the real Solod stdlib.
// When `go test` runs, this shim provides identical behaviour via fmt.
package errors

import "fmt"

// New returns a new sentinel error. Identical semantics to the So version.
func New(msg string) error {
	return fmt.Errorf("%s", msg)
}
