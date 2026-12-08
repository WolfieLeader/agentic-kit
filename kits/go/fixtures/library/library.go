// Package library holds code that only some profiles report.
package library

import (
	"fmt"
	"time"
)

// Report prints, which a service and a library must not do.
func Report(name string) {
	fmt.Println(name) // want forbidigo
}

// This comment does not start with the name of what it documents. // want godoclint
func Version() string { return "1" }

// Zone returns the host's time zone, which a library must not depend on.
func Zone() *time.Location {
	return time.Local // want forbidigo
}
