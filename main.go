package main

import (
	"fmt"     // for printing/converting values
	"os"      // for reading/writing files and accessing CLI args
	"strconv" // for converting strings to numbers
	"strings" // for string manipulation utilities
	"unicode" // for character classification (upper/lower/letter)
)

// main is the entry point — it just kicks off processing
func main() {
	startProcessing()
}

// startProcessing reads the input file, applies all transformations, and writes the result
func startProcessing() {
	// read the input file whose path is the first CLI argument
	data, err := os.ReadFile(os.Args[1])
	// crash with a helpful message if the file couldn't be read
	checkError(err)

	// split the file content into a slice of words (whitespace-separated tokens)
	words := splitByWhitespace(string(data))

	// apply all transformation tags (hex, bin, low, up, cap, a→an) to the word slice
	words = applyTags(words)

	// remove the tag tokens themselves, leaving only the transformed content words
	words = removeTags(words)

	// join words with spaces into one string
	sentence := strings.Join(words, " ")

	// fix punctuation spacing (no space before , . ! ? : ;) and add space after if missing
	sentence = fixPunctuation(sentence)

	// fix single-quote spacing so quoted phrases aren't padded with extra spaces
	sentence = fixQuotes(sentence)

	// write the final result to the output file (second CLI argument)
	err = os.WriteFile(os.Args[2], []byte(sentence), 0644)
	// crash if the file couldn't be written
	checkError(err)
}

// splitByWhitespace splits a string on any whitespace (spaces, tabs, newlines)
// and returns a slice of non-empty tokens
func splitByWhitespace(s string) []string {
	// strings.Fields handles all whitespace types and ignores leading/trailing spaces
	return strings.Fields(s)
}

// applyTags iterates over the word slice and applies transformation tags in-place.
// Tags look like (hex), (bin), (low), (up), (cap), (low, N), (up, N), (cap, N)
func applyTags(words []string) []string {
	// loop through every word by index so we can look at neighbours
	for i, word := range words {
		switch word {

		// (hex) — convert the preceding word from hexadecimal to decimal
		case "(hex)":
			// only act if there is a word before this one
			if i > 0 {
				// parse the previous word as a base-16 integer
				n, err := strconv.ParseInt(words[i-1], 16, 64)
				// replace the previous word with its decimal string if parsing succeeded
				if err == nil {
					words[i-1] = fmt.Sprint(n)
				}
			}

		// (bin) — convert the preceding word from binary to decimal
		case "(bin)":
			// only act if there is a word before this one
			if i > 0 {
				// parse the previous word as a base-2 integer
				n, err := strconv.ParseInt(words[i-1], 2, 64)
				// replace the previous word with its decimal string if parsing succeeded
				if err == nil {
					words[i-1] = fmt.Sprint(n)
				}
			}

		// (low) — convert the single preceding word to lowercase
		case "(low)":
			// only act if there is a word before this one
			if i > 0 {
				words[i-1] = strings.ToLower(words[i-1])
			}

		// (up) — convert the single preceding word to uppercase
		case "(up)":
			// only act if there is a word before this one
			if i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])
			}

		// (cap) — capitalise (title-case) the single preceding word
		case "(cap)":
			// only act if there is a word before this one
			if i > 0 {
				words[i-1] = titleCase(words[i-1])
			}

		// (low, — start of a (low, N) pair; the next token holds "N)"
		case "(low,":
			// parse the count from the following token, e.g. "3)" → 3
			n := parseCount(words, i)
			// apply lowercase to the N words that appear before this tag
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = strings.ToLower(words[i-j])
			}

		// (up, — start of a (up, N) pair; the next token holds "N)"
		case "(up,":
			// parse the count from the following token
			n := parseCount(words, i)
			// apply uppercase to the N words that appear before this tag
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = strings.ToUpper(words[i-j])
			}

		// (cap, — start of a (cap, N) pair; the next token holds "N)"
		case "(cap,":
			// parse the count from the following token
			n := parseCount(words, i)
			// apply title-case to the N words that appear before this tag
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = titleCase(words[i-j])
			}

		// handle the article "a" → "an" when the next word starts with a vowel or 'h'
		default:
			// check that the current word is exactly "a" (case-sensitive) and a next word exists
			if word == "a" && i+1 < len(words) {
				// get the very first character of the next word (lowercased for comparison)
				first := unicode.ToLower(rune(words[i+1][0]))
				// replace "a" with "an" for vowels and the letter h
				if first == 'a' || first == 'e' || first == 'i' || first == 'o' || first == 'u' || first == 'h' {
					words[i] = "an"
				}
			}
		}
	}
	// return the modified slice
	return words
}

// parseCount reads "N)" from words[i+1] and returns N as an integer.
// Used to extract the number from compound tags like (low, 3).
func parseCount(words []string, i int) int {
	// make sure the next token exists
	if i+1 >= len(words) {
		return 0
	}
	// the next token looks like "3)" — trim the closing parenthesis
	raw := strings.TrimSuffix(words[i+1], ")")
	// convert the trimmed string to an integer
	n, err := strconv.Atoi(raw)
	// return 0 if parsing fails so callers can skip the loop safely
	if err != nil {
		return 0
	}
	return n
}

// removeTags returns a new slice with all transformation tag tokens stripped out.
// Tags are: (hex), (bin), (low), (up), (cap), (low,, (up,, (cap,, and the trailing "N)" tokens.
func removeTags(words []string) []string {
	// set of single-token tags to remove
	tags := map[string]bool{
		"(hex)": true,
		"(bin)": true,
		"(low)": true,
		"(up)":  true,
		"(cap)": true,
	}
	// set of compound-tag openers whose following "N)" token must also be removed
	compoundTags := map[string]bool{
		"(low,": true,
		"(up,":  true,
		"(cap,": true,
	}

	// result holds the words we want to keep
	result := []string{}
	// skipNext flags that the current word is the "N)" part of a compound tag
	skipNext := false

	for _, w := range words {
		// if the previous iteration flagged this token for removal, skip it
		if skipNext {
			skipNext = false // reset the flag
			continue
		}
		// skip simple tags like (hex), (low), etc.
		if tags[w] {
			continue
		}
		// skip compound-tag openers and flag the next token for removal too
		if compoundTags[w] {
			skipNext = true // the "N)" token that follows should also be dropped
			continue
		}
		// keep all other words
		result = append(result, w)
	}
	return result
}

// titleCase capitalises the first letter of a word and lowercases all subsequent letters.
// e.g. "hELLO" → "Hello"
func titleCase(s string) string {
	// nothing to do for empty strings
	if s == "" {
		return s
	}
	// convert the whole string to a rune slice for safe Unicode handling
	runes := []rune(s)
	// uppercase the very first character
	runes[0] = unicode.ToUpper(runes[0])
	// lowercase every character after the first
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

// fixPunctuation ensures punctuation marks (, . ! ? : ;) have no space before them
// and are followed by exactly one space (unless another punctuation mark comes next).
func fixPunctuation(s string) string {
	// isPunct reports whether a byte is one of the six handled punctuation characters
	isPunct := func(b byte) bool {
		return b == '.' || b == ',' || b == '!' || b == '?' || b == ';' || b == ':'
	}

	// build the result character-by-character using a string builder for efficiency
	var b strings.Builder
	// work on a byte slice so we can inspect neighbours easily
	bs := []byte(strings.TrimSpace(s))
	n := len(bs)

	for i := 0; i < n; i++ {
		c := bs[i]

		if isPunct(c) {
			// remove any space that was buffered immediately before this punctuation
			cur := b.String()
			if len(cur) > 0 && cur[len(cur)-1] == ' ' {
				b.Reset()
				b.WriteString(cur[:len(cur)-1])
			}
			// write the punctuation mark itself
			b.WriteByte(c)
			// skip any spaces that already follow the punctuation in the input
			// so we don't end up with a double-space when we add our own below
			for i+1 < n && bs[i+1] == ' ' {
				i++
			}
			// add exactly one space after punctuation, unless the next char is
			// also punctuation or we've reached the end of the string
			if i+1 < n && !isPunct(bs[i+1]) {
				b.WriteByte(' ')
			}
		} else {
			// normal character — just append it
			b.WriteByte(c)
		}
	}

	// trim any trailing space the loop may have left
	return strings.TrimRight(b.String(), " ")
}

// fixQuotes removes the extra spaces that appear just inside single-quote pairs.
// e.g. "I said ' hello ' to him" -> "I said 'hello' to him"
// Rule: drop the space immediately after an opening quote, and the space immediately before a closing quote.
func fixQuotes(s string) string {
	// build the result rune-by-rune
	var b strings.Builder
	// track whether we are currently inside an open single-quote
	insideQuote := false

	runes := []rune(s)

	for i, ch := range runes {
		if ch == '\'' {
			if !insideQuote {
				// opening quote: write it, then skip the space right after it (if any)
				b.WriteRune(ch)
				insideQuote = true
			} else {
				// closing quote: drop any space buffered immediately before it
				cur := b.String()
				if len(cur) > 0 && cur[len(cur)-1] == ' ' {
					b.Reset()
					b.WriteString(cur[:len(cur)-1])
				}
				// write the closing quote and leave the quoted section
				b.WriteRune(ch)
				insideQuote = false
			}
		} else if ch == ' ' && insideQuote && i > 0 && runes[i-1] == '\'' {
			// space immediately after an opening quote — drop it
			continue
		} else {
			// all other characters — just append
			b.WriteRune(ch)
		}
	}

	return b.String()
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
