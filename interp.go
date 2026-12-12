package ox

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/xo/ox/strcase"
)

var (
	// DefaultLookup retrieves keys from the [Context]'s config loaders.
	DefaultLookup = func(ctx *Context, typ ConfigType, key string) (any, error) {
		if ctx.Override != nil {
			switch v, ok, err := ctx.Override(typ, key); {
			case err != nil:
				return nil, err
			case ok:
				return v, nil
			}
		}
		if ctx.Loader != nil {
			switch v, ok, err := ctx.Loader(ctx, typ, key); {
			case err != nil:
				return nil, err
			case ok:
				return v, nil
			}
		}
		return nil, nil
	}
	// DefaultInterpolate is the default interpolation func.
	DefaultInterpolate = InterpolateVar
	// DefaultOps are default ops used by [InterpolateVar].
	DefaultOps = map[string]func(string, string) (string, error){
		// remove the shortest prefix that matches a pattern
		"#": func(s, v string) (string, error) {
			return trimPattern(s, v, true, false)
		},
		// remove the longest prefix that matches a pattern
		"##": func(s, v string) (string, error) {
			return trimPattern(s, v, true, true)
		},
		// remove the shortest suffix that matches a pattern
		"%": func(s, v string) (string, error) {
			return trimPattern(s, v, false, false)
		},
		// remove the longest suffix that matches a pattern
		"%%": func(s, v string) (string, error) {
			return trimPattern(s, v, false, true)
		},
		// upper case the first character, when it matches a pattern
		"^": func(s, v string) (string, error) {
			return casePattern(s, v, unicode.ToUpper, false)
		},
		// upper case each character that matches a pattern
		"^^": func(s, v string) (string, error) {
			return casePattern(s, v, unicode.ToUpper, true)
		},
		// lower case the first character, when it matches a pattern
		",": func(s, v string) (string, error) {
			return casePattern(s, v, unicode.ToLower, false)
		},
		// lower case each character that matches a pattern
		",,": func(s, v string) (string, error) {
			return casePattern(s, v, unicode.ToLower, true)
		},
		// replace one
		"/": func(s, v string) (string, error) {
			str, rep, ok := strings.Cut(v, "/")
			if !ok {
				return "", fmt.Errorf("%w %q: missing /", ErrInvalidOp, v)
			}
			re, err := regexp.Compile(str)
			if err != nil {
				return "", fmt.Errorf("%w invalid regexp %q: %w", ErrInvalidOp, str, err)
			}
			if m := re.FindStringIndex(s); m != nil {
				return string(slices.Replace([]byte(s), m[0], m[1], []byte(rep)...)), nil
			}
			return s, nil
		},
		// replace all
		"//": func(s, v string) (string, error) {
			str, rep, ok := strings.Cut(v, "/")
			if !ok {
				return "", fmt.Errorf("%w %q: missing /", ErrInvalidOp, v)
			}
			re, err := regexp.Compile(str)
			if err != nil {
				return "", fmt.Errorf("%w invalid regexp %q: %w", ErrInvalidOp, str, err)
			}
			return re.ReplaceAllString(s, rep), nil
		},
		// substring, as bash takes it: ${VAR:offset} and ${VAR:offset:length}
		":": func(s, idx string) (string, error) {
			r := []rune(s)
			offStr, lenStr, hasLen := strings.Cut(idx, ":")
			off, ok := parseIndex(offStr)
			if !ok {
				return "", fmt.Errorf("%w offset %q", ErrInvalidOp, idx)
			}
			// a negative offset counts from the end, and an offset past
			// either end gives an empty value
			if off < 0 {
				off += len(r)
			}
			if off < 0 || len(r) < off {
				return "", nil
			}
			end := len(r)
			if hasLen {
				n, ok := parseIndex(lenStr)
				switch {
				case !ok:
					return "", fmt.Errorf("%w length %q", ErrInvalidOp, idx)
				case 0 <= n:
					end = min(off+n, len(r))
				default:
					// a negative length counts from the end
					if end += n; end < off {
						return "", fmt.Errorf("%w length %q: the end is before the offset", ErrInvalidOp, idx)
					}
				}
			}
			return string(r[off:end]), nil
		},
		// default
		":-": func(s, v string) (string, error) {
			if s == "" {
				return v, nil
			}
			return s, nil
		},
		// apply filter
		"|": func(s, v string) (string, error) {
			f, ok := DefaultFilters[strings.TrimSpace(v)]
			if !ok {
				return "", fmt.Errorf("%w: %q", ErrInvalidFilter, v)
			}
			return f(s), nil
		},
		// default
		"||": func(s, v string) (string, error) {
			if s == "" {
				return v, nil
			}
			return s, nil
		},
	}
	// DefaultOpFormatFunc is the default op format func used by [InterpolateVar].
	DefaultOpFormatFunc = func(format string, v any) (any, error) {
		return fmt.Sprintf(format, v), nil
	}
	// DefaultFilters are default filters used by [InterpolateVar].
	DefaultFilters = map[string]func(string) string{
		"lower":    strings.ToLower,
		"upper":    strings.ToUpper,
		"camel":    strcase.ForceCamelIdentifier,
		"snake":    strcase.ToSnake,
		"ident":    strcase.ToIdentifier,
		"kebab":    strcase.ToKebab,
		"plural":   strcase.Pluralize,
		"singular": strcase.Singularize,
		"trim":     strings.TrimSpace,
		"base":     filepath.Base,
		"dir":      filepath.Dir,
		"md5": func(s string) string {
			b := md5.Sum([]byte(s))
			return fmt.Sprintf("%x", string(b[:]))
		},
		"sha1": func(s string) string {
			b := sha1.Sum([]byte(s))
			return fmt.Sprintf("%x", string(b[:]))
		},
		"sha256": func(s string) string {
			b := sha256.Sum256([]byte(s))
			return fmt.Sprintf("%x", string(b[:]))
		},
		"sha512": func(s string) string {
			b := sha512.Sum512([]byte(s))
			return fmt.Sprintf("%x", string(b[:]))
		},
	}
)

// InterpolateVar interpolates variables based on registered config loaders
// defined on the [Context].
//
// Interplates variables of the form:
//
//	$KEY
//	${KEY}
//	${KEY|filter}
//	${KEY||default|filter}
//	$TYPE{KEY}
//	$TYPE{KEY|filter}
//	$TYPE{KEY||default|filter}
//	${TYPE::KEY}
//	${TYPE::KEY|filter}
//	${TYPE::KEY||default|filter}
//	${KEY%str}
//	${KEY%%str}
//	${KEY@str}
//	${KEY^str}
//	${KEY^^str}
//	${KEY/str/rep}
//	${KEY//str/rep}
//	${KEY:offset}
//	${KEY:offset:length}
//	${KEY^}
//	${KEY^^}
//	${KEY,}
//	${KEY,,}
//
// Where the above are:
//
//	KEY - the key name
//	TYPE - the config loader type, or ANY for the first loader that has the key
//	default - a default value
//	filter - a filter defined in [DefaultFilters]
//	str - a string
//	rep - a replacement string
//	offset - a offset into the string; negative values are allowed
//	length - an end index, as in s[offset:length]; see D19
//
// See [DefaultKeyLoader] for the list of specially recognized keys.
//
// Built-in filters (see [DefaultFilters]):
//
//	lower - lower case
//	upper - upper case
//	camel - camel case
//	snake - snake case
//	ident - ident case
//	kebab - kebab case
//	plural - the plural of the last word, as in [strcase.Pluralize]
//	singular - the singular of the last word, as in [strcase.Singularize]
//	trim - trim space
//	base - file path base
//	dir - file path dir
//	md5 - md5 hash
//	sha1 - sha1 hash
//	sha256 - sha256 hash
//	sha512 - sha512 hash
//
// Built-in Bash-like string variable operators (see [DefaultOps]):
//
//	#, ## - remove the shortest or the longest prefix that matches a glob
//	%, %% - remove the shortest or the longest suffix that matches a glob
//	^, ^^ - upper case the first character, or each one, that matches a glob
//	,, ,, - lower case the first character, or each one, that matches a glob
//	/, // - replace the first match, or each match, of a regexp
//	: - substring, from an offset and with a length, as in bash
//	:-, || - a default for an empty value
//	| - a filter
//
// A special Go formatting operator, @, is also provided that applies Go's
// standard formatting. That is, a key such as `${KEY@%f}` will be interpolated
// as the equivalent of `fmt.Sprintf("%f", <key value>)`.
//
// Interpolation examples:
//
//	$APPNAME
//	${APPNAME|upper}
//	$ENV{MY_VALUE|lower||default_value}
//	${env::MY_VALUE|lower||default_value}
//	$YAML{a.key.path|upper}
//	${yaml::a.key.path||default_value|upper}
//	${\$.store.book[*].author}
//	${APPVERSION#v}
//	${my_rate@%e}
//	${MY_VALUE//foo/bar||default_value|upper}
//	${env::MY_VALUE%foo|upper}
func InterpolateVar(ctx *Context, v any) (any, error) {
	str, ok := v.(string)
	if !ok || str == "" {
		return v, nil
	}
	var sb strings.Builder
	r := []rune(str)
	for i, n := 0, len(r); i < n; i++ {
		switch {
		case r[i] == '\\':
			// a run of backslashes is as written, so that a Windows path
			// keeps its separators. Before a $, as in bash, each pair is one
			// backslash, and an odd last one escapes the $ (D55)
			j := i
			for j < n && r[j] == '\\' {
				j++
			}
			if j == n || r[j] != '$' {
				_, _ = sb.WriteString(string(r[i:j]))
				i = j - 1
				continue
			}
			_, _ = sb.WriteString(strings.Repeat(`\`, (j-i)/2))
			if (j-i)%2 == 1 {
				_ = sb.WriteByte('$')
				i = j
				continue
			}
			i = j - 1
			continue
		case r[i] != '$':
			_, _ = sb.WriteRune(r[i])
			continue
		}
		// read var
		typ, key, extent, bracket, end := readVar(r, i, n)
		// fmt.Fprintf(os.Stderr, "type: %q key: %q, transform: %t end: %d\n", typ, key, transform, end)
		if end == -1 || (typ == "" && key == "") {
			_ = sb.WriteByte('$')
			continue
		}
		// fmt.Fprintf(os.Stderr, "captured: %q type: %q key: %q trans: %t\n", string(r[i:end]), typ, key, transform)
		ct := ConfigType(strings.ToLower(typ))
		if ct == "any" {
			// $ANY{KEY} asks each loader, as $KEY does
			ct = AnyT
		}
		s, err := lookup(ctx, ct, key, bracket)
		switch {
		case errors.Is(err, ErrUnknownKey):
			// empty string
		case err != nil:
			formatVarError(&sb, typ, key, extent, bracket, err)
		default:
			_, _ = sb.WriteString(s)
		}
		i = end - 1
	}
	return sb.String(), nil
}

// formatVarError formats a var error to the string builder.
func formatVarError(sb *strings.Builder, typ, key string, extent, bracket bool, err error) {
	_, _ = sb.WriteString("!(ERROR: $")
	if !extent {
		_ = sb.WriteByte('{')
	}
	_, _ = sb.WriteString(typ)
	if extent && bracket && typ != "" {
		_ = sb.WriteByte('{')
	}
	if typ != "" && !extent {
		_, _ = sb.WriteString("::")
	}
	_, _ = sb.WriteString(key)
	if extent && bracket && typ == "" {
		_ = sb.WriteByte('{')
	}
	if bracket {
		_ = sb.WriteByte('}')
	}
	_, _ = fmt.Fprintf(sb, ": %v)", err)
}

// lookup retrieves a type/key from the context, and transforms it if
// applicable.
func lookup(ctx *Context, typ ConfigType, key string, transform bool) (string, error) {
	var ops string
	if i := strings.IndexFunc(key, isOp); i != -1 && transform {
		key, ops = key[:i], key[i:]
	}
	// lookup
	v, err := ctx.Lookup(ctx, typ, key)
	switch {
	case errors.Is(err, ErrUnknownKey):
		v = ""
	case err != nil:
		return "", err
	}
	// apply transforms
	if transform && len(ops) != 0 {
		if v, err = apply(v, ops); err != nil {
			return "", err
		}
	}
	return marshal[string](v)
}

// apply applies the string ops to the string.
func apply(v any, ops string) (any, error) {
	var op, str string
	for ops != "" {
		op, str, ops = readOp(ops)
		if op == "@" {
			var err error
			if v, err = DefaultOpFormatFunc(str, v); err != nil {
				return nil, err
			}
			continue
		}
		f, ok := DefaultOps[op]
		if !ok && len(op) == 2 {
			// the second character is not part of the op, so it starts the
			// value of the op
			if f, ok = DefaultOps[op[:1]]; ok {
				str = op[1:] + str
			}
		}
		if !ok {
			return nil, fmt.Errorf("%w: %w %q", ErrNotImplemented, ErrInvalidOp, op)
		}
		s, err := asString[string](v)
		if err != nil {
			return nil, err
		}
		if v, err = f(s, str); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// readVar reads a var in r.
func readVar(r []rune, i, n int) (string, string, bool, bool, int) {
	// fmt.Fprintf(os.Stderr, "readvar: %q\n", string(r[i:n]))
	var typ, key string
	var extent bool
	c := peek(r, i+1, n)
	switch {
	case 'A' <= c && c <= 'Z':
		typ, i = readType(r, i+1, n)
		c = peek(r, i, n)
		extent = true
	case c == '{':
		i++
	}
	bracket := false
	if c == '{' {
		// open bracket
		if key, i = readBracket(r, i+1, n); i == -1 {
			return "", "", false, false, -1
		}
		bracket = true
	}
	// if empty type, cut type at :: if within {} -- ie, ${typ::key}
	if typ == "" && key != "" && bracket {
		if s, after, ok := strings.Cut(key, "::"); ok {
			typ, key = s, after
		}
	}
	switch {
	case typ == "" && key == "":
		return "", "", false, false, n
	case key == "":
		typ, key = "", typ
	}
	return typ, key, extent, bracket, min(i, n)
}

// readType reads a variable type between '$' and '{'.
func readType(r []rune, i, n int) (string, int) {
	start := i
	for ; i < n; i++ {
		if r[i] != '_' && !unicode.IsUpper(r[i]) && !unicode.IsDigit(r[i]) {
			break
		}
	}
	return string(r[start:i]), i
}

// readBracket reads until the first unescaped '$' or '}', or breaks when a
// newline ('\n', '\r') is encountered.
func readBracket(r []rune, i, n int) (string, int) {
	var v []rune
	var c, prev rune
	for ; i < n; i++ {
		switch c = r[i]; {
		case c == '\n', c == '\r':
			return "", -1
		case prev != '\\' && c == '$':
			return "", -1
		case prev != '\\' && c == '}':
			return string(v), i + 1
		case prev == '\\':
			prev = c
			fallthrough
		case c != '\\':
			v = append(v, r[i])
		default:
			prev = c
		}
	}
	return "", -1
}

// readOp reads the next op from ops.
func readOp(ops string) (string, string, string) {
	op, ops := ops[0:1], ops[1:]
	f := rune(op[0])
	if len(ops) != 0 && isOpSecond(rune(ops[0]), f) {
		op += string(ops[0])
		ops = ops[1:]
	}
	if f != '%' && f != '#' && f != '^' && f != ',' && f != '@' {
		if i := opIndex(ops, f); i != -1 {
			return op, ops[:i], ops[i:]
		}
	}
	return op, ops, ""
}

// opIndex returns the index for the next op. For '/' and ':' continues to the
// next op.
func opIndex(ops string, op rune) int {
	if i := strings.IndexFunc(ops, isOp); i != -1 {
		switch c := rune(ops[i]); {
		case c == op && (op == '/' || op == ':'):
			if j := strings.IndexFunc(ops[i+1:], isOp); j != -1 {
				return i + j + 1
			}
		default:
			return i
		}
	}
	return -1
}

// isOp returns true if r is an allowed op character.
func isOp(r rune) bool {
	switch r {
	case '#', '%', '^', ',', ':', '/', '|', '@':
		return true
	}
	return false
}

// isOpSecond returns true if r is an allowed second op character.
func isOpSecond(r, f rune) bool {
	if (f == '#' || f == '%' || f == '^' || f == ',' || f == '@') && f != r {
		return false
	}
	switch r {
	case '#', '%', '^', ',', ':', '/', '|', '@', '?', '=', '+', '-':
		return true
	}
	return false
}

// trimPattern removes the shortest or the longest prefix or suffix of s that
// matches the pattern, as bash does for ${X#p}, ${X##p}, ${X%p} and ${X%%p}.
// The pattern is a glob: `*` matches any text, `?` matches one character, and
// `[...]` matches one character of a set, with `[!...]` or `[^...]` for the
// characters not in the set. Any other character matches itself.
func trimPattern(s, pattern string, prefix, longest bool) (string, error) {
	re, err := globRegexp(pattern)
	if err != nil {
		return "", fmt.Errorf("%w pattern %q: %w", ErrInvalidOp, pattern, err)
	}
	// the indexes where a prefix ends, or where a suffix starts
	idx := make([]int, 0, len(s)+1)
	for i := range s {
		idx = append(idx, i)
	}
	idx = append(idx, len(s))
	// a short prefix ends at a low index, and a short suffix starts at a
	// high index
	if prefix == longest {
		slices.Reverse(idx)
	}
	for _, i := range idx {
		switch {
		case prefix && re.MatchString(s[:i]):
			return s[i:], nil
		case !prefix && re.MatchString(s[i:]):
			return s[:i], nil
		}
	}
	return s, nil
}

// casePattern changes the case of the first character of s, or of each
// character when all is true, with f, as bash does for ${X^p}, ${X^^p},
// ${X,p} and ${X,,p}. A character changes only when it matches the glob
// pattern of [trimPattern]. An empty pattern matches each character.
func casePattern(s, pattern string, f func(rune) rune, all bool) (string, error) {
	if pattern == "" {
		pattern = "?"
	}
	re, err := globRegexp(pattern)
	if err != nil {
		return "", fmt.Errorf("%w pattern %q: %w", ErrInvalidOp, pattern, err)
	}
	r := []rune(s)
	for i, c := range r {
		if re.MatchString(string(c)) {
			r[i] = f(c)
		}
		if !all {
			break
		}
	}
	return string(r), nil
}

// globRegexp returns the anchored regexp of a glob pattern. See
// [trimPattern].
func globRegexp(pattern string) (*regexp.Regexp, error) {
	var sb strings.Builder
	_, _ = sb.WriteString(`^(?s:`)
	r := []rune(pattern)
	for i := 0; i < len(r); i++ {
		switch c := r[i]; c {
		case '*':
			_, _ = sb.WriteString(`.*`)
		case '?':
			_, _ = sb.WriteString(`.`)
		case '[':
			j := i + 1
			if j < len(r) && (r[j] == '!' || r[j] == '^') {
				j++
			}
			// a ] right after the [ is part of the set
			if j < len(r) && r[j] == ']' {
				j++
			}
			for j < len(r) && r[j] != ']' {
				j++
			}
			if j >= len(r) {
				// no closing ], so the [ matches itself
				_, _ = sb.WriteString(regexp.QuoteMeta(string(c)))
				continue
			}
			set := r[i+1 : j]
			_ = sb.WriteByte('[')
			if len(set) != 0 && (set[0] == '!' || set[0] == '^') {
				_ = sb.WriteByte('^')
				set = set[1:]
			}
			for _, d := range set {
				if d == '\\' || d == '[' || d == ']' || d == '^' {
					_ = sb.WriteByte('\\')
				}
				_, _ = sb.WriteRune(d)
			}
			_ = sb.WriteByte(']')
			i = j
		default:
			_, _ = sb.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	_, _ = sb.WriteString(`)$`)
	return regexp.Compile(sb.String())
}

// parseInt parses an int.
// parseIndex parses an offset or a length of the substring operator. An
// empty offset or length is 0, as in bash.
func parseIndex(s string) (int, bool) {
	if strings.TrimSpace(s) == "" {
		return 0, true
	}
	return parseInt(s)
}

func parseInt(s string) (int, bool) {
	i, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return int(i), err == nil
}
