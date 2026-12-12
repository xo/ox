package strcase

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Initialisms is a set of initialisms.
type Initialisms struct {
	known map[string]string
	post  map[string]string
	max   int
}

// New creates a new set of initialisms.
func New(initialisms ...string) (*Initialisms, error) {
	ini := &Initialisms{
		known: make(map[string]string),
		post:  make(map[string]string),
	}
	if err := ini.Add(initialisms...); err != nil {
		return nil, err
	}
	return ini, nil
}

// NewDefaults creates a default set of known, common initialisms.
func NewDefaults() (*Initialisms, error) {
	ini, err := New(CommonInitialisms()...)
	if err != nil {
		return nil, err
	}
	var pairs []string
	for _, s := range CommonPlurals() {
		pairs = append(pairs, s+"S", s+"s")
	}
	if err := ini.Post(pairs...); err != nil {
		return nil, err
	}
	return ini, nil
}

// Add adds a known initialisms.
func (ini *Initialisms) Add(initialisms ...string) error {
	for _, s := range initialisms {
		s = strings.ToUpper(s)
		if len(s) < 2 {
			return fmt.Errorf("invalid initialism %q", s)
		}
		ini.known[s], ini.max = s, max(ini.max, len(s))
	}
	return nil
}

// Post adds a key, value pair to the initialisms and post map.
func (ini *Initialisms) Post(pairs ...string) error {
	if len(pairs)%2 != 0 {
		return fmt.Errorf("invalid pairs length %d", len(pairs))
	}
	for i := 0; i < len(pairs); i += 2 {
		s := strings.ToUpper(pairs[i])
		if s != strings.ToUpper(pairs[i+1]) {
			return fmt.Errorf("invalid pair %q, %q", pairs[i], pairs[i+1])
		}
		ini.known[s] = pairs[i+1]
		ini.post[pairs[i+1]] = pairs[i+1]
		ini.max = max(ini.max, len(s))
	}
	return nil
}

// CamelToSnake converts name from camel case ("AnIdentifier") to snake case
// ("an_identifier").
//
// A word starts at a capital letter that follows a lower case letter. A run
// of capital letters splits into the known initialisms at its start, and the
// rest of the run is one word. When a lower case letter follows the run, the
// last capital letter starts the next word, so "HTTPServer" is
// "http_server". A single s after the run makes a plural, so "UserIDs" is
// "user_ids". Characters other than letters do not change.
func (ini *Initialisms) CamelToSnake(name string) string {
	var b strings.Builder
	b.Grow(len(name) + len(name)/2)
	wasLetter := false
	for i := 0; i < len(name); {
		r, n := decodeRune(name, i)
		if !isUpperRune(r) {
			isLetter := isLetterRune(r)
			if isLetter && !wasLetter && ini.afterDigits(name, i) {
				b.WriteByte('_')
			}
			writeLower(&b, name[i:i+n])
			wasLetter, i = isLetter, i+n
			continue
		}
		// i to j is a run of capitals, and k is the start of its last rune
		j, k := i+n, i
		for j < len(name) {
			r, n := decodeRune(name, j)
			if !isUpperRune(r) {
				break
			}
			k, j = j, j+n
		}
		end, plural := j, false
		if j < len(name) {
			r, n := decodeRune(name, j)
			switch {
			case r == 's' && (len(name) <= j+n || !isLowerRune(firstRune(name[j+n:]))):
				plural = true
			case isLowerRune(r) && i < k:
				end = k
			}
		}
		if wasLetter || ini.afterDigits(name, i) {
			b.WriteByte('_')
		}
		ini.segment(&b, name[i:end])
		if end < j {
			b.WriteByte('_')
			writeLower(&b, name[end:j])
		}
		if plural {
			b.WriteByte('s')
			j++
		}
		wasLetter, i = true, j
	}
	return b.String()
}

// CamelToSnakeIdentifier converts name from camel case to a snake case
// identifier.
func (ini *Initialisms) CamelToSnakeIdentifier(name string) string {
	return ToIdentifier(ini.CamelToSnake(name))
}

// SnakeToCamel converts name to CamelCase.
//
// A word that is a known initialism is in capitals. A word that is a known
// initialism and an s, such as "ids", is the plural of the initialism, such
// as "IDs".
func (ini *Initialisms) SnakeToCamel(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for word := range strings.SplitSeq(name, "_") {
		switch v, ok := ini.lookup(word); {
		case word == "":
		case ok:
			b.WriteString(v)
		default:
			if n := len(word); 2 < n && word[n-1] == 's' {
				if v, ok := ini.lookup(word[:n-1]); ok && !hasLower(v) {
					b.WriteString(v)
					b.WriteByte('s')
					continue
				}
			}
			writeTitle(&b, word)
		}
	}
	return b.String()
}

// SnakeToCamelIdentifier converts name to its CamelCase identifier (first
// letter is capitalized).
func (ini *Initialisms) SnakeToCamelIdentifier(name string) string {
	return ini.SnakeToCamel(ToIdentifier(name))
}

// ForceCamelIdentifier forces name to its CamelCase specific to Go
// ("AnIdentifier").
func (ini *Initialisms) ForceCamelIdentifier(name string) string {
	if name == "" {
		return ""
	}
	return ini.SnakeToCamelIdentifier(ini.CamelToSnake(name))
}

// ForceLowerCamelIdentifier forces the first portion of an identifier to be
// lower case ("anIdentifier").
func (ini *Initialisms) ForceLowerCamelIdentifier(name string) string {
	if name == "" {
		return ""
	}
	name = ini.CamelToSnake(name)
	first, _, _ := strings.Cut(name, "_")
	name = ini.SnakeToCamelIdentifier(name)
	return strings.ToLower(first) + name[len(first):]
}

// Peek returns the next longest possible initialism in v.
func (ini *Initialisms) Peek(r []rune) string {
	// do no work
	if len(r) < 2 {
		return ""
	}
	// peek next few runes, up to max length of the largest known initialism
	var i int
	for n := min(len(r), ini.max); i < n && unicode.IsLetter(r[i]); i++ {
	}
	// bail if not enough letters
	if i < 2 {
		return ""
	}
	// encode the runes once, and keep the end of each
	var buf [64]byte
	var ends [64]int
	n := min(ini.max, i+1, len(r), len(ends)-1)
	b := buf[:0]
	for j := range n {
		b = utf8.AppendRune(b, r[j])
		ends[j+1] = len(b)
	}
	// determine if common initialism
	for i = n; i >= 2; i-- {
		k := b[:ends[i]]
		if s, ok := ini.known[string(k)]; ok {
			return s
		}
		if s, ok := ini.post[string(k)]; ok {
			return s
		}
	}
	return ""
}

// Is indicates whether or not s is a registered initialism.
func (ini *Initialisms) Is(s string) bool {
	_, ok := ini.lookup(s)
	return ok
}

// lookup returns the value of s, in any case, in the known initialisms.
func (ini *Initialisms) lookup(s string) (string, bool) {
	if ini.max < len(s) {
		return "", false
	}
	var buf [32]byte
	b := buf[:0]
	for i := range len(s) {
		if utf8.RuneSelf <= s[i] {
			v, ok := ini.known[strings.ToUpper(s)]
			return v, ok
		}
		b = append(b, toUpper(s[i]))
	}
	v, ok := ini.known[string(b)]
	return v, ok
}

// segment writes s, a run of capitals, in lower case, as the known
// initialisms at its start and one word for the rest, with an underscore
// between each.
func (ini *Initialisms) segment(b *strings.Builder, s string) {
	for first := true; s != ""; first = false {
		if !first {
			b.WriteByte('_')
		}
		n := len(s)
		for m := min(len(s), ini.max); 2 <= m; m-- {
			if _, ok := ini.known[s[:m]]; ok {
				n = m
				break
			}
		}
		writeLower(b, s[:n])
		if n == len(s) {
			return
		}
		s = s[n:]
		// the rest is one word, unless it starts with an initialism
		if !ini.hasPrefix(s) {
			b.WriteByte('_')
			writeLower(b, s)
			return
		}
	}
}

// hasPrefix returns true when s starts with a known initialism.
func (ini *Initialisms) hasPrefix(s string) bool {
	for m := min(len(s), ini.max); 2 <= m; m-- {
		if _, ok := ini.known[s[:m]]; ok {
			return true
		}
	}
	return false
}

// afterDigits returns true when name[:i] ends with a known initialism that
// ends with a digit, such as "UTF8".
func (ini *Initialisms) afterDigits(name string, i int) bool {
	if i == 0 || !isDigitByte(name[i-1]) {
		return false
	}
	t := i
	for 0 < t && i-t < ini.max && (isDigitByte(name[t-1]) || isUpper(name[t-1])) {
		t--
	}
	for ; t < i-1; t++ {
		if _, ok := ini.known[name[t:i]]; ok && isUpper(name[t]) {
			return true
		}
	}
	return false
}

// decodeRune returns the rune at s[i] and its length.
func decodeRune(s string, i int) (rune, int) {
	if s[i] < utf8.RuneSelf {
		return rune(s[i]), 1
	}
	return utf8.DecodeRuneInString(s[i:])
}

// firstRune returns the first rune of s.
func firstRune(s string) rune {
	r, _ := decodeRune(s, 0)
	return r
}

// isUpperRune returns true when r is an upper case letter.
func isUpperRune(r rune) bool {
	if r < utf8.RuneSelf {
		return 'A' <= r && r <= 'Z'
	}
	return unicode.IsUpper(r)
}

// isLowerRune returns true when r is a lower case letter.
func isLowerRune(r rune) bool {
	if r < utf8.RuneSelf {
		return 'a' <= r && r <= 'z'
	}
	return unicode.IsLower(r)
}

// isLetterRune returns true when r is a letter.
func isLetterRune(r rune) bool {
	if r < utf8.RuneSelf {
		return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z'
	}
	return unicode.IsLetter(r)
}

// isDigitByte returns true when c is an ASCII digit.
func isDigitByte(c byte) bool {
	return '0' <= c && c <= '9'
}

// writeLower writes s in lower case to b.
func writeLower(b *strings.Builder, s string) {
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			if isUpper(c) {
				c += 'a' - 'A'
			}
			b.WriteByte(c)
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(unicode.ToLower(r))
		i += n
	}
}

// writeTitle writes s to b with its first rune in upper case and the rest in
// lower case.
func writeTitle(b *strings.Builder, s string) {
	r, n := decodeRune(s, 0)
	b.WriteRune(unicode.ToUpper(r))
	writeLower(b, s[n:])
}
