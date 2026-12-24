package ox

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
)

// TestFlagSuggestion holds the suggestion for an unknown long flag (D61).
func TestFlagSuggestion(t *testing.T) {
	flags := func() *FlagSet {
		return Flags().
			String("name", "the name", Short("n"), Aliases("title", "t")).
			Bool("debug", "debug").
			Bool("secret", "a hidden flag", Hidden(true)).
			String("delim", "the delimiter", Short("d"), ShortOnly()).
			Bool("alone", "a flag alone", SoleArg())
	}
	tests := []struct {
		name string
		args []string
		opts []Option
		exp  string
	}{
		{"swapped letters", ss(`--naem//ox`), nil, "--name"},
		{"with a value", ss(`--naem=ox`), nil, "--name"},
		{"without case", ss(`--NAME=ox`), nil, "--name"},
		{"alias", ss(`--titel=ox`), nil, "--title"},
		{"negated form", ss(`--no-debg`), []Option{NegateBools()}, "--no-debug"},
		{"no negated form", ss(`--no-debg`), nil, ""},
		{"flag of the parent", ss(`sub//--debgu`), nil, "--debug"},
		{"too far", ss(`--unknown`), nil, ""},
		{"one letter", ss(`--x`), nil, ""},
		{"two letters", ss(`--xy`), nil, ""},
		{"short flag", ss(`-x`), nil, ""},
		{"hidden", ss(`--secrte`), nil, ""},
		{"short only", ss(`--delmi`), nil, ""},
		{"sole arg", ss(`--aloen`), nil, ""},
		{"distance match off", ss(`--naem`), []Option{Help(MaxDist(-1))}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := append([]Option{
				Usage("app", "an app"),
				flags(),
				Sub(Usage("sub", "a sub command"), Exec(func() {})),
				Exec(func() {}),
				Args(test.args...),
			}, test.opts...)
			err := RunError(context.Background(), opts...)
			var fe *FlagError
			switch {
			case !errors.Is(err, ErrUnknownFlag):
				t.Fatalf("expected %v, got: %v", ErrUnknownFlag, err)
			case !errors.As(err, &fe):
				t.Fatalf("expected a *FlagError, got: %T", err)
			case fe.Suggested != test.exp:
				t.Errorf("expected %q, got: %q", test.exp, fe.Suggested)
			case (fe.ErrorDetails() == "") != (test.exp == ""):
				t.Errorf("expected details for %q, got: %q", test.exp, fe.ErrorDetails())
			}
		})
	}
}

// TestFlagSuggestionOutput holds that the default error handler writes the
// suggestion after the error.
func TestFlagSuggestionOutput(t *testing.T) {
	var buf bytes.Buffer
	ctx, err := NewContext(
		Usage("app", "an app"),
		Flags().String("name", "the name"),
		Exec(func() {}),
		Pipe(strings.NewReader(""), &buf, &buf),
		Args("--naem"),
	)
	if err != nil {
		t.Fatal(err)
	}
	var code int
	ctx.Exit = func(c int) { code = c }
	ctx.OnErr = OnErrExit
	if err = ctx.Parse(); err == nil {
		t.Fatal("expected an error")
	}
	DefaultErrorHandler(ctx)(err)
	if s, exp := buf.String(), "error: --naem: unknown flag\n\nDid you mean this?\n  --name\n\n"; s != exp {
		t.Errorf("expected %q, got: %q", exp, s)
	}
	if code != 1 {
		t.Errorf("expected exit code 1, got: %d", code)
	}
}

// TestValidArgsText holds the texts of the errors of ValidArgs.
func TestValidArgsText(t *testing.T) {
	tests := []struct {
		name             string
		minimum, maximum int
		args             []string
		exp              string
	}{
		{"one, got none", 1, 1, nil, "takes 1 arg"},
		{"one, got two", 1, 1, ss(`a//b`), "takes 1 arg"},
		{"two, got one", 2, 2, ss(`a`), "takes 2 args"},
		{"range", 1, 3, nil, "takes 1-3 args"},
		{"none", 0, 0, ss(`a`), "takes no args"},
		{"one, got one", 1, 1, ss(`a`), ""},
		{"two, got two", 2, 2, ss(`a//b`), ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := RunError(
				context.Background(),
				Usage("app", "an app"),
				ValidArgs(test.minimum, test.maximum),
				Exec(func() {}),
				Args(test.args...),
			)
			if test.exp == "" {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidArgCount) || !strings.HasSuffix(err.Error(), ": "+test.exp) {
				t.Errorf("expected %q, got: %v", test.exp, err)
			}
		})
	}
}

// TestParseErrorText holds that the error of a value names its type and not
// the func of strconv, and that it still wraps the error of strconv.
func TestParseErrorText(t *testing.T) {
	tests := []struct {
		typ   Type
		value string
		cause error
		exp   string
	}{
		{IntT, "many", strconv.ErrSyntax, `invalid value: "many" is not a valid int`},
		{Int8T, "300", strconv.ErrRange, `invalid value: "300" is out of range for int8`},
		{Uint16T, "-1", strconv.ErrSyntax, `invalid value: "-1" is not a valid uint16`},
		{Float64T, "x", strconv.ErrSyntax, `invalid value: "x" is not a valid float64`},
		{Complex128T, "x", strconv.ErrSyntax, `invalid value: "x" is not a valid complex128`},
		{BoolT, "FAL", strconv.ErrSyntax, `invalid value: "FAL" is not a valid bool`},
		{PortRangeT, "70000", strconv.ErrRange, `invalid value: invalid conversion: invalid port range "70000": "70000" is out of range for uint16`},
	}
	for _, test := range tests {
		t.Run(string(test.typ), func(t *testing.T) {
			v, err := test.typ.New()
			if err != nil {
				t.Fatal(err)
			}
			err = v.Set(test.value)
			var ne *strconv.NumError
			switch {
			case err == nil || err.Error() != test.exp:
				t.Errorf("expected %q, got: %v", test.exp, err)
			case !errors.Is(err, test.cause):
				t.Errorf("expected %v in %v", test.cause, err)
			case !errors.As(err, &ne):
				t.Errorf("expected a *strconv.NumError in %v", err)
			}
		})
	}
}

// TestRepeatableText holds which flags get the text of a repeatable flag.
func TestRepeatableText(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		exp  string
	}{
		{"string", nil, "a value"},
		{"slice", []Option{Option(SliceT)}, "a value (repeatable)"},
		{"array", []Option{Option(ArrayT)}, "a value (repeatable)"},
		{"map", []Option{Option(MapT)}, "a value (repeatable)"},
		{"required", []Option{Option(SliceT), Required()}, "a value (repeatable) (required)"},
		{"own spec", []Option{Option(SliceT), Spec("TAG...")}, "a value"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g, err := NewFlag("v", "a value", test.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if s := (&CommandHelp{}).FlagUsage(g); s != test.exp {
				t.Errorf("expected %q, got: %q", test.exp, s)
			}
		})
	}
}
