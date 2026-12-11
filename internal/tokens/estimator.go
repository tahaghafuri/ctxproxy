package tokens

import (
	"unicode/utf8"
)

// Estimate returns a fast, zero-allocation-friendly token count estimate for text.
// Uses ~4 characters per token for typical English/code, which is accurate within
// ~10–15% without pulling in a full tokenizer.
func Estimate(text string) int {
	if len(text) == 0 {
		return 0
	}
	runes := utf8.RuneCountInString(text)
	// Code and English average ~3.8 chars/token.
	est := (runes + 3) / 4
	if est < 1 {
		return 1
	}
	return est
}
