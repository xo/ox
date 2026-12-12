// Package strcase provides methods to convert CamelCase to and from snake_case.
//
// Correctly recognizes common (Go idiomatic) initialisms (HTTP, XML, etc) with
// the ability to define/override/add initialisms.
//
// [Pluralize] and [Singularize] change the last word of an identifier to the
// plural or the singular, as in "user_account" and "user_accounts". They use
// tables of English nouns and no regular expressions. The rule for the
// longest end of a word wins, as in the method of Damian Conway, "An
// Algorithmic Approach to English Pluralization" (1998).
package strcase

import (
	"unicode"
	"unicode/utf8"
)

// Defaults is the set of default (common) initialisms used by the package
// level conversions funcs.
var Defaults *Initialisms

func init() {
	// initialize common default initialisms
	var err error
	if Defaults, err = NewDefaults(); err != nil {
		panic(err)
	}
}

// CamelToSnake converts name from camel case ("AnIdentifier") to snake case
// ("an_identifier").
func CamelToSnake(name string) string {
	return Defaults.CamelToSnake(name)
}

// CamelToSnakeIdentifier converts name from camel case to a snake case
// identifier.
func CamelToSnakeIdentifier(name string) string {
	return Defaults.CamelToSnakeIdentifier(name)
}

// SnakeToCamel converts name to CamelCase.
func SnakeToCamel(name string) string {
	return Defaults.SnakeToCamel(name)
}

// SnakeToCamelIdentifier converts name to its CamelCase identifier (first
// letter is capitalized).
func SnakeToCamelIdentifier(name string) string {
	return Defaults.SnakeToCamelIdentifier(name)
}

// ForceCamelIdentifier forces name to its CamelCase specific to Go
// ("AnIdentifier").
func ForceCamelIdentifier(name string) string {
	return Defaults.ForceCamelIdentifier(name)
}

// ForceLowerCamelIdentifier forces the first portion of an identifier to be
// lower case ("anIdentifier").
func ForceLowerCamelIdentifier(name string) string {
	return Defaults.ForceLowerCamelIdentifier(name)
}

// IsInitialism returns true when s is a registered default initialism.
func IsInitialism(s string) bool {
	return Defaults.Is(s)
}

// ToIdentifier cleans s so that it is usable as an identifier.
//
// Substitutes invalid characters with an underscore, removing leading
// numbers/underscores and trailing underscores.
//
// Additionally collapses multiple underscores to a single underscore.
//
// Makes no changes to case.
func ToIdentifier(s string) string {
	return toIdent(s, '_', false)
}

// ToSnake cleans s to snake_case.
//
// Substitutes invalid characters with an underscore, removing leading
// numbers/underscores and trailing underscores.
//
// Additionally collapses multiple underscores to a single underscore.
//
// Converts entire string to lower case.
func ToSnake(s string) string {
	return toIdent(s, '_', true)
}

// ToKebab changes s to kebab-case.
//
// Substitutes invalid characters with a hyphen, removing leading
// numbers/hyphens and trailing hyphens.
//
// Additionally collapses multiple hyphens to a single hyphen.
//
// Converts entire string to lower case.
func ToKebab(s string) string {
	return toIdent(s, '-', true)
}

// CommonInitialisms returns the set of common initialisms.
//
// Originally built from the list in golang.org/x/lint @ 738671d.
//
// Note: golang.org/x/lint has since been deprecated, and some additional
// initialisms have since been added.
func CommonInitialisms() []string {
	return []string{
		"ACL",
		"API",
		"ASCII",
		"CPU",
		"CSS",
		"CSV",
		"DNS",
		"EOF",
		"GPU",
		"GUID",
		"HTML",
		"HTTP",
		"HTTPS",
		"ID",
		"IP",
		"JSON",
		"LHS",
		"QPS",
		"RAM",
		"RHS",
		"RPC",
		"SLA",
		"SMTP",
		"SQL",
		"SSH",
		"TCP",
		"TLS",
		"TSV",
		"TTL",
		"UDP",
		"UI",
		"UID",
		"URI",
		"URL",
		"UTC",
		"UTF8",
		"UUID",
		"VM",
		"XML",
		"XMPP",
		"XSRF",
		"XSS",
		"YAML",
	}
}

// CommonPlurals returns initialisms that have a common plural of s.
func CommonPlurals() []string {
	return []string{
		"ACL",
		"API",
		"CPU",
		"CSV",
		"GPU",
		"GUID",
		"ID",
		"IP",
		"TSV",
		"UID",
		"UID",
		"URI",
		"URL",
		"UUID",
		"VM",
	}
}

// toIdent converts s to an identifier, with repl in place of each run of
// characters that are not valid. It removes the numbers and the repl at the
// start, and the repl at the end. When lower is true, the identifier is in
// lower case.
func toIdent(s string, repl rune, lower bool) string {
	b := make([]byte, 0, len(s))
	sep, started := false, false
	for _, r := range s {
		switch {
		case r == repl || !isIdentifierChar(r, repl):
			sep = started
			continue
		case !started && unicode.IsNumber(r):
			continue
		case sep:
			b = utf8.AppendRune(b, repl)
			sep = false
		}
		started = true
		switch {
		case lower && 'A' <= r && r <= 'Z':
			b = append(b, byte(r)+('a'-'A'))
		case lower && utf8.RuneSelf <= r:
			b = utf8.AppendRune(b, unicode.ToLower(r))
		default:
			b = utf8.AppendRune(b, r)
		}
	}
	if len(b) == len(s) && string(b) == s {
		return s
	}
	return string(b)
}

// isIdentifierChar determines if ch is a valid character for a Go identifier.
//
// See: go/src/go/scanner/scanner.go.
func isIdentifierChar(ch, repl rune) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == repl || ch >= 0x80 && unicode.IsLetter(ch) ||
		'0' <= ch && ch <= '9' || ch >= 0x80 && unicode.IsDigit(ch)
}
