// Package resources holds the app's files that are built into the binary.
package resources

import _ "embed"

// Root is the root HTML page every page is rendered into.
//
//go:embed views/app.html
var Root string
