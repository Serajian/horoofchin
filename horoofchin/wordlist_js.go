//go:build js && wasm

package horoofchin

// wordsGz is empty in the browser: embedding the word list would add it to
// every byte of the module, forcing the two to download one after the other.
// The page fetches it in parallel and hands it over with SetWordList.
var wordsGz []byte
