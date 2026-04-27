package main

import (
	"strings"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// titleCase
// ─────────────────────────────────────────────────────────────────────────────

func TestTitleCase(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"all lowercase", "hello", "Hello"},
		{"all uppercase", "WORLD", "World"},
		{"mixed case", "hElLo", "Hello"},
		{"already title case", "Hello", "Hello"},
		{"single char lower", "a", "A"},
		{"single char upper", "Z", "Z"},
		{"empty string", "", ""},
		{"digits only", "123", "123"},
		{"unicode letter", "über", "Über"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := titleCase(tt.input)
			if got != tt.want {
				t.Errorf("titleCase(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// splitByWhitespace
// ─────────────────────────────────────────────────────────────────────────────

func TestSplitByWhitespace(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLen int
	}{
		{"single word", "hello", 1},
		{"two words", "hello world", 2},
		{"multiple spaces", "a   b", 2},
		{"leading spaces", "  hi", 1},
		{"trailing spaces", "hi  ", 1},
		{"tab separated", "a\tb", 2},
		{"newline separated", "a\nb", 2},
		{"mixed whitespace", "a \t\n b", 2},
		{"empty", "", 0},
		{"only whitespace", "   \t\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitByWhitespace(tt.input)
			if len(got) != tt.wantLen {
				t.Errorf("len = %d; want %d  (tokens: %v)", len(got), tt.wantLen, got)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// parseCount
// ─────────────────────────────────────────────────────────────────────────────

func TestParseCount(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		i     int
		want  int
	}{
		{"normal count", []string{"x", "(low,", "3)"}, 1, 3},
		{"count of 1", []string{"x", "(up,", "1)"}, 1, 1},
		{"large count", []string{"x", "(cap,", "99)"}, 1, 99},
		{"no following token", []string{"x", "(low,"}, 1, 0},
		{"non-numeric token", []string{"x", "(low,", "abc)"}, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseCount(tt.words, tt.i)
			if got != tt.want {
				t.Errorf("parseCount = %d; want %d", got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// applyTags — (hex)
// ─────────────────────────────────────────────────────────────────────────────

func TestApplyTags_Hex(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{"lowercase hex", []string{"ff", "(hex)"}, "255"},
		{"uppercase hex", []string{"FF", "(hex)"}, "255"},
		{"mixed case hex", []string{"1B", "(hex)"}, "27"},
		{"single digit", []string{"a", "(hex)"}, "10"},
		{"zero", []string{"0", "(hex)"}, "0"},
		{"invalid hex", []string{"ZZ", "(hex)"}, "ZZ"}, // unchanged
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyTags(append([]string{}, tt.input...))
			if got[0] != tt.want {
				t.Errorf("applyTags(%v)[0] = %q; want %q", tt.input, got[0], tt.want)
			}
		})
	}
}

func TestApplyTags_HexAtStart_NoPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()
	applyTags([]string{"(hex)"}) // no preceding word — must not panic
}

// ─────────────────────────────────────────────────────────────────────────────
// applyTags — (bin)
// ─────────────────────────────────────────────────────────────────────────────

func TestApplyTags_Bin(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{"simple binary", []string{"1010", "(bin)"}, "10"},
		{"all ones", []string{"1111", "(bin)"}, "15"},
		{"zero", []string{"0", "(bin)"}, "0"},
		{"one", []string{"1", "(bin)"}, "1"},
		{"invalid binary", []string{"29", "(bin)"}, "29"}, // unchanged
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyTags(append([]string{}, tt.input...))
			if got[0] != tt.want {
				t.Errorf("applyTags(%v)[0] = %q; want %q", tt.input, got[0], tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// applyTags — (low), (up), (cap)
// ─────────────────────────────────────────────────────────────────────────────

func TestApplyTags_SingleCaseTags(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{"(low) upper input", []string{"HELLO", "(low)"}, "hello"},
		{"(low) already low", []string{"hello", "(low)"}, "hello"},
		{"(up) lower input", []string{"hello", "(up)"}, "HELLO"},
		{"(up) already upper", []string{"HELLO", "(up)"}, "HELLO"},
		{"(cap) lower", []string{"hello", "(cap)"}, "Hello"},
		{"(cap) all caps", []string{"HELLO", "(cap)"}, "Hello"},
		{"(cap) mixed", []string{"hElLo", "(cap)"}, "Hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyTags(append([]string{}, tt.input...))
			if got[0] != tt.want {
				t.Errorf("applyTags(%v)[0] = %q; want %q", tt.input, got[0], tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// applyTags — (low, N), (up, N), (cap, N)
// ─────────────────────────────────────────────────────────────────────────────

func TestApplyTags_CompoundTags(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string // expected values at indices 0, 1, 2…
	}{
		{
			"(low, 2)",
			[]string{"HELLO", "WORLD", "(low,", "2)"},
			[]string{"hello", "world"},
		},
		{
			"(up, 2)",
			[]string{"hello", "world", "(up,", "2)"},
			[]string{"HELLO", "WORLD"},
		},
		{
			"(cap, 3)",
			[]string{"the", "quick", "brown", "(cap,", "3)"},
			[]string{"The", "Quick", "Brown"},
		},
		{
			"count larger than words — no panic",
			[]string{"hi", "(low,", "10)"},
			[]string{"hi"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("unexpected panic: %v", r)
				}
			}()
			got := applyTags(append([]string{}, tt.input...))
			for i, w := range tt.want {
				if got[i] != w {
					t.Errorf("[%d] = %q; want %q  (full: %v)", i, got[i], w, got)
				}
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// applyTags — "a" → "an"
// ─────────────────────────────────────────────────────────────────────────────

func TestApplyTags_AToAn(t *testing.T) {
	becomeAn := []string{"apple", "elephant", "igloo", "orange", "umbrella", "hour"}
	for _, next := range becomeAn {
		t.Run("an before "+next, func(t *testing.T) {
			got := applyTags([]string{"a", next})
			if got[0] != "an" {
				t.Errorf("[a %s][0] = %q; want %q", next, got[0], "an")
			}
		})
	}

	stayA := []string{"ball", "cat", "dog", "fox", "game", "jump"}
	for _, next := range stayA {
		t.Run("a stays before "+next, func(t *testing.T) {
			got := applyTags([]string{"a", next})
			if got[0] != "a" {
				t.Errorf("[a %s][0] = %q; want %q", next, got[0], "a")
			}
		})
	}

	t.Run("a at end of slice — no panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("unexpected panic: %v", r)
			}
		}()
		applyTags([]string{"a"})
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// removeTags
// ─────────────────────────────────────────────────────────────────────────────

func TestRemoveTags(t *testing.T) {
	t.Run("all simple tags removed", func(t *testing.T) {
		for _, tag := range []string{"(hex)", "(bin)", "(low)", "(up)", "(cap)"} {
			got := removeTags([]string{"word", tag, "word2"})
			for _, w := range got {
				if w == tag {
					t.Errorf("tag %q not removed; result: %v", tag, got)
				}
			}
		}
	})

	t.Run("compound opener and N) both removed", func(t *testing.T) {
		for _, opener := range []string{"(low,", "(up,", "(cap,"} {
			got := removeTags([]string{"word", opener, "2)"})
			for _, w := range got {
				if w == opener || w == "2)" {
					t.Errorf("token %q not removed; result: %v", w, got)
				}
			}
		}
	})

	t.Run("content words preserved", func(t *testing.T) {
		got := removeTags([]string{"keep", "(up)", "these", "(low)", "words"})
		if strings.Join(got, " ") != "keep these words" {
			t.Errorf("got %v; want [keep these words]", got)
		}
	})

	t.Run("empty input", func(t *testing.T) {
		got := removeTags([]string{})
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("only tags returns empty", func(t *testing.T) {
		got := removeTags([]string{"(hex)", "(low,", "3)"})
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// fixPunctuation
// ─────────────────────────────────────────────────────────────────────────────

func TestFixPunctuation(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"space before comma", "hello , world", "hello, world"},
		{"space before period", "end .", "end."},
		{"space before exclaim", "wow !", "wow!"},
		{"space before question", "really ?", "really?"},
		{"space before colon", "note :", "note:"},
		{"space before semicolon", "done ;", "done;"},
		{"no space after comma", "one,two", "one, two"},
		{"no space after period", "end.next", "end. next"},
		{"already correct comma", "hello, world", "hello, world"},
		{"already correct period", "The end.", "The end."},
		{"ellipsis no spaces", "wait...", "wait..."},
		{"multiple fixes", "hi , there . ok", "hi, there. ok"},
		{"empty string", "", ""},
		{"only punctuation", ".", "."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fixPunctuation(tt.input)
			if got != tt.want {
				t.Errorf("fixPunctuation(%q)\n  got  %q\n  want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// fixQuotes
// ─────────────────────────────────────────────────────────────────────────────

func TestFixQuotes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"spaces inside quotes removed", "I said ' hello ' to him", "I said 'hello' to him"},
		{"no quotes unchanged", "no quotes here", "no quotes here"},
		{"quote no inner spaces", "say 'hi' now", "say 'hi' now"},
		{"multi-word quote", "a ' big deal ' here", "a 'big deal' here"},
		{"empty string", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fixQuotes(tt.input)
			if got != tt.want {
				t.Errorf("fixQuotes(%q)\n  got  %q\n  want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// End-to-end pipeline
// ─────────────────────────────────────────────────────────────────────────────

func runPipeline(input string) string {
	words := splitByWhitespace(input)
	words = applyTags(words)
	words = removeTags(words)
	sentence := strings.Join(words, " ")
	sentence = fixPunctuation(sentence)
	sentence = fixQuotes(sentence)
	return sentence
}

func TestPipeline(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"hex conversion", "the value is ff (hex)", "the value is 255"},
		{"binary conversion", "the flag is 1010 (bin)", "the flag is 10"},
		{"uppercase tag", "say it (up)", "say IT"},
		{"capitalise tag", "say hello (cap)", "say Hello"},
		{"capitalise N words", "the quick brown (cap, 2)", "the Quick Brown"},
		{"a before vowel", "I ate a apple", "I ate an apple"},
		{"a before h", "it was a honest mistake", "it was an honest mistake"},
		{"a before consonant", "I have a cat", "I have a cat"},
		{"punctuation spacing", "Hello , world . ok ?", "Hello, world. ok?"},
		{"quote spacing", "She said ' good morning ' .", "She said 'good morning'."},
		{"hex and bin combined", "ff (hex) and 1010 (bin) done", "255 and 10 done"},
		{"empty input", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runPipeline(tt.input)
			if got != tt.want {
				t.Errorf("pipeline(%q)\n  got  %q\n  want %q", tt.input, got, tt.want)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Panic safety — nothing should ever panic on unusual-but-valid input
// ─────────────────────────────────────────────────────────────────────────────

func TestNoPanics(t *testing.T) {
	cases := []struct {
		name string
		fn   func()
	}{
		{"applyTags empty", func() { applyTags([]string{}) }},
		{"applyTags only (hex)", func() { applyTags([]string{"(hex)"}) }},
		{"applyTags only (bin)", func() { applyTags([]string{"(bin)"}) }},
		{"applyTags only (low)", func() { applyTags([]string{"(low)"}) }},
		{"applyTags only (up)", func() { applyTags([]string{"(up)"}) }},
		{"applyTags only (cap)", func() { applyTags([]string{"(cap)"}) }},
		{"applyTags only a", func() { applyTags([]string{"a"}) }},
		{"applyTags (low, no count)", func() { applyTags([]string{"word", "(low,"}) }},
		{"removeTags empty", func() { removeTags([]string{}) }},
		{"fixPunctuation empty", func() { fixPunctuation("") }},
		{"fixQuotes empty", func() { fixQuotes("") }},
		{"titleCase empty", func() { titleCase("") }},
		{"splitByWhitespace empty", func() { splitByWhitespace("") }},
		{"pipeline empty", func() { runPipeline("") }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("unexpected panic: %v", r)
				}
			}()
			tt.fn()
		})
	}
}
