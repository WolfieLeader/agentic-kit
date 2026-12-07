// Package library holds code that only some profiles report.
package library

import "fmt"

// Report prints, which a service and a library must not do.
func Report(name string) {
	fmt.Println(name) // want forbidigo
}

// This comment does not start with the name of what it documents. // want godoclint
func Version() string { return "1" }
