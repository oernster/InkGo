// Package inkgo holds the files built into the app from the repository's
// root: the AppLoad manifest that names it, its logo, its licence and its
// version. A Go package can embed only files at or below its own folder, which
// is why this one sits here; only the commands import it.
package inkgo

import _ "embed" // the files below

// Manifest is the AppLoad manifest, which names the app.
//
//go:embed appload/external.manifest.json
var Manifest []byte

// Logo is the app's logo, a PNG.
//
//go:embed assets/app-icon.png
var Logo []byte

// Licence is the licence the app is released under.
//
//go:embed LICENSE
var Licence string

// Version is the VERSION file's text: the one place the app's version is
// written.
//
//go:embed VERSION
var Version string

// LicenceAddress is where Licence is published.
const LicenceAddress = "https://www.gnu.org/licenses/gpl-3.0.html"
