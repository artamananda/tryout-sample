// Package assets holds data files bundled into the binary.
package assets

import _ "embed"

// RegionsJSON lists Indonesian provinces (with their island group) and their
// regencies/cities, used to place CPNS formations on the map.
//
//go:embed regions.json
var RegionsJSON []byte
