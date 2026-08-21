//go:build !js

package horoofchin

import _ "embed"

// wordsGz is the Persian word list produced by ./tools/dictgen, derived from
// hazm's words.dat (https://github.com/sobhe/hazm, MIT licensed).
//
//go:embed data/words.txt.gz
var wordsGz []byte
