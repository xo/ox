package ox

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// getoptOpts returns the options of a command for the tests of GNU
// getopt_long: flags with a short name only, a bool flag, a count, a flag
// with an optional value, and an int flag.
func getoptOpts(more ...Option) []Option {
	return append([]Option{
		Usage("app", "an app"),
		Flags().
			Bool("one", "list one file per line", Short("1"), ShortOnly()).
			String("delimiter", "use DELIM in place of TAB", Short("d"), Spec("DELIM"), ShortOnly()).
			String("color", "color the output", Short("c"), OptionalValue("WHEN"), NoArg(true, "auto")).
			String("context", "the context").
			Bool("verbose", "write more", Short("v")).
			Count("level", "the level", Short("l")).
			Int("lines", "the number of lines", Short("n")),
	}, more...)
}

// getoptRun runs the command of opts with args, and returns the vars that
// the command line set, in order, the args, and the error.
func getoptRun(t *testing.T, args []string, opts ...Option) ([]string, []string, error) {
	t.Helper()
	var vars, rest []string
	var stdout bytes.Buffer
	err := RunError(context.Background(), append(opts,
		Exec(func(ctx context.Context, v []string) error {
			c, _ := Ctx(ctx)
			for k, val := range c.Vars {
				if val.WasSet() {
					s, _ := val.Get()
					vars = append(vars, k+"="+s)
				}
			}
			rest = v
			return nil
		}),
		Args(args...),
		Pipe(nil, &stdout, &stdout),
	)...)
	slices.Sort(vars)
	return vars, rest, err
}

func TestShortOnly(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		opts  []Option
		vars  []string
		rest  []string
		kind  error
		text  string
		abbrv bool
	}{
		{"short name", ss(`-1`), nil, ss(`one=true`), nil, nil, "", false},
		{"short name with a value", ss(`-d//,`), nil, ss(`delimiter=,`), nil, nil, "", false},
		{"short name in a cluster", ss(`-1d,`), nil, ss(`delimiter=,//one=true`), nil, nil, "", false},
		{"long name", ss(`--one`), nil, nil, nil, ErrUnknownFlag, "--one: unknown flag", false},
		{"long name with a value", ss(`--delimiter=,`), nil, nil, nil, ErrUnknownFlag, "--delimiter: unknown flag", false},
		{"one letter name", ss(`--1`), nil, nil, nil, ErrUnknownFlag, "--1: unknown flag", false},
		{"prefix with Abbrev", ss(`--del=,`), nil, nil, nil, ErrUnknownFlag, "--del: unknown flag", true},
		{"prefix of another flag with Abbrev", ss(`--o`), nil, nil, nil, ErrUnknownFlag, "--o: unknown flag", true},
		{"prefix that matches one flag with Abbrev", ss(`--co=x`), nil, ss(`context=x`), nil, nil, "", true},
		{"no negated form", ss(`--no-one`), []Option{NegateBools()}, nil, nil, ErrUnknownFlag, "--no-one: unknown flag", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := getoptOpts(test.opts...)
			if test.abbrv {
				opts = append(opts, Abbrev())
				// --co matches only --context, because --color has a
				// short name only in this case
				opts[1] = Flags().
					Bool("one", "one", Short("1"), ShortOnly()).
					String("delimiter", "delim", Short("d"), ShortOnly()).
					String("color", "color", Short("c"), ShortOnly()).
					String("context", "the context")
			}
			vars, rest, err := getoptRun(t, test.args, opts...)
			switch {
			case test.kind == nil && err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case test.kind != nil && !errors.Is(err, test.kind):
				t.Fatalf("expected error %v, got: %v", test.kind, err)
			case test.kind != nil && err.Error() != test.text:
				t.Errorf("expected %q, got: %q", test.text, err.Error())
			case test.kind != nil:
				return
			}
			if !slices.Equal(vars, test.vars) {
				t.Errorf("expected vars %q, got: %q", test.vars, vars)
			}
			if !slices.Equal(rest, test.rest) {
				t.Errorf("expected args %q, got: %q", test.rest, rest)
			}
		})
	}
}

func TestShortOnlyHelp(t *testing.T) {
	flags := func() FlagSet {
		return *Flags().
			Bool("one", "list one file per line", Short("1"), ShortOnly()).
			String("delimiter", "use DELIM in place of TAB", Short("d"), Spec("DELIM"), ShortOnly()).
			String("color", "color the output", Short("c"), OptionalValue("WHEN"), ShortOnly()).
			Var("set-option", "set an option", HookT, Default(func(*Context, string) error { return nil }), Short("o"), Spec("NAME"), AllowPlus(), ShortOnly()).
			Bool("verbose", "write more", Short("v")).
			Int("lines", "the number of lines")
	}
	tests := []struct {
		name string
		opts []Option
		exp  string
	}{
		{"flags", nil, `app an app

Usage:
  app [flags] [args]

Flags:
  -1                   list one file per line
  -d DELIM             use DELIM in place of TAB
  -c[WHEN]             color the output
  -o, +o NAME          set an option
  -v,     --verbose    write more
          --lines int  the number of lines
  -h,     --help       show help, then exit
`},
		{"psql's layout", []Option{HelpColumn(24)}, `app an app

Usage:
  app [flags] [args]

Flags:
  -1                    list one file per line
  -d DELIM              use DELIM in place of TAB
  -c[WHEN]              color the output
  -o, +o NAME           set an option
  -v, --verbose         write more
      --lines int       the number of lines
  -h, --help            show help, then exit
`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fs := flags()
			var stdout bytes.Buffer
			err := RunError(context.Background(),
				Usage("app", "an app"),
				Help(test.opts...),
				Option(&fs),
				Args("--help"),
				Pipe(nil, &stdout, &stdout),
			)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if s := stdout.String(); s != test.exp {
				t.Errorf("expected:\n%s\ngot:\n%s", test.exp, s)
			}
		})
	}
}

func TestShortOnlyComp(t *testing.T) {
	tests := []struct {
		args []string
		exp  string
	}{
		{ss(`__completeNoDesc//-`), "-1\n-d\n--color\n-c\n--context\n--verbose\n-v\n--level\n-l\n--lines\n-n\n--help\n-h\n:36\n"},
		{ss(`__completeNoDesc//--`), "--color\n--context\n--verbose\n--level\n--lines\n--help\n:36\n"},
	}
	for _, test := range tests {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			var stdout bytes.Buffer
			ctx, err := NewContext(append(getoptOpts(Help(), Comp()), Args(test.args...), Pipe(nil, &stdout, &stdout))...)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if err := ctx.Parse(); !errors.Is(err, ErrExit) {
				t.Fatalf("expected ErrExit, got: %v", err)
			}
			if s := stdout.String(); s != test.exp {
				t.Errorf("expected %q, got: %q", test.exp, s)
			}
		})
	}
}

func TestShortOnlyErrors(t *testing.T) {
	hook := func(*Context) error { return nil }
	tests := []struct {
		name string
		opt  func() Option
		exp  string
	}{
		{"no short name", func() Option { return Flags().Bool("one", "one", ShortOnly()) }, "flag one: ShortOnly: invalid value: the flag has no short name"},
		{"an alias", func() Option { return Flags().Bool("one", "one", Short("1"), Aliases("uno"), ShortOnly()) }, "flag one: ShortOnly: invalid value: an alias is a long name"},
		{"a hidden alias", func() Option { return Flags().Bool("one", "one", Short("1"), HiddenAliases("uno"), ShortOnly()) }, "flag one: ShortOnly: invalid value: an alias is a long name"},
		{"a negated form", func() Option { return Flags().Bool("one", "one", Short("1"), Negatable(true), ShortOnly()) }, "flag one: ShortOnly: invalid value: a negated form is a long name"},
		{"a help value", func() Option {
			return Flags().String("mode", "mode", Short("m"), OptionalValue("MODE"), HelpValue("fast", "go fast", hook), ShortOnly())
		}, "flag mode: ShortOnly: invalid value: a help value is a long name"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				err, _ := recover().(error)
				switch {
				case err == nil:
					t.Fatalf("expected a panic with an error")
				case !errors.Is(err, ErrInvalidValue):
					t.Fatalf("expected ErrInvalidValue, got: %v", err)
				case err.Error() != test.exp:
					t.Errorf("expected %q, got: %q", test.exp, err.Error())
				}
			}()
			_, _ = NewCommand(Usage("app", "an app"), test.opt())
		})
	}
}

func TestShortOnlyTag(t *testing.T) {
	args := struct {
		One   bool   `ox:"one per line,short:1,shortonly"`
		Delim string `ox:"the delimiter,short:d,shortonly"`
	}{}
	if err := RunError(context.Background(),
		Usage("app", "an app"),
		From(&args),
		Exec(func() {}),
		Args("-1", "-d", ","),
	); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !args.One || args.Delim != "," {
		t.Errorf("expected true and %q, got: %t and %q", ",", args.One, args.Delim)
	}
	err := RunError(context.Background(),
		Usage("app", "an app"),
		From(&args),
		Exec(func() {}),
		Args("--one"),
	)
	if !errors.Is(err, ErrUnknownFlag) {
		t.Errorf("expected ErrUnknownFlag, got: %v", err)
	}
}

func TestFlagError(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		opts    []Option
		kind    Error
		arg     string
		flag    string
		value   string
		matches []string
		text    string
	}{
		{"unknown short", ss(`-z`), nil, ErrUnknownFlag, "-z", "", "", nil, "-z: unknown flag"},
		{"unknown short in a cluster", ss(`-vz`), nil, ErrUnknownFlag, "-z", "", "", nil, "-z: unknown flag"},
		{"unknown long", ss(`--foo=x`), nil, ErrUnknownFlag, "--foo", "", "", nil, "--foo: unknown flag"},
		{"missing short value", ss(`-n`), nil, ErrMissingArgument, "-n", "lines", "", nil, "-n: missing argument"},
		{"missing short value in a cluster", ss(`-vn`), nil, ErrMissingArgument, "-n", "lines", "", nil, "-n: missing argument"},
		{"missing long value", ss(`--lines`), nil, ErrMissingArgument, "--lines", "lines", "", nil, "--lines: missing argument"},
		{"bad short value", ss(`-n//x`), nil, ErrInvalidValue, "-n", "lines", "x", nil, `-n: invalid value: strconv.ParseInt: parsing "x": invalid syntax`},
		{"bad short value in the word", ss(`-nx`), nil, ErrInvalidValue, "-n", "lines", "x", nil, `-n: invalid value: strconv.ParseInt: parsing "x": invalid syntax`},
		{"bad long value", ss(`--lines=x`), nil, ErrInvalidValue, "--lines", "lines", "x", nil, `--lines: invalid value: strconv.ParseInt: parsing "x": invalid syntax`},
		{"bad bool value", ss(`--verbose=x`), nil, ErrInvalidValue, "--verbose", "verbose", "x", nil, `--verbose: invalid value: strconv.ParseBool: parsing "x": invalid syntax`},
		{"ambiguous", ss(`--co`), []Option{Abbrev()}, ErrAmbiguousFlag, "--co", "", "", ss(`--color//--context`), "--co: ambiguous flag: --color, --context"},
		{"ambiguous in the order of the flags", ss(`--l`), []Option{Abbrev()}, ErrAmbiguousFlag, "--l", "", "", ss(`--level//--lines`), "--l: ambiguous flag: --level, --lines"},
		{"unexpected", ss(`--verbose=1`), []Option{Getopt()}, ErrUnexpectedArgument, "--verbose", "verbose", "1", nil, "--verbose: unexpected argument"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := getoptRun(t, test.args, getoptOpts(test.opts...)...)
			var fe *FlagError
			switch {
			case !errors.As(err, &fe):
				t.Fatalf("expected a *FlagError, got: %T %v", err, err)
			case !errors.Is(err, test.kind):
				t.Errorf("expected errors.Is to find %v", test.kind)
			case fe.Kind != test.kind:
				t.Errorf("expected kind %v, got: %v", test.kind, fe.Kind)
			case fe.Arg != test.arg:
				t.Errorf("expected arg %q, got: %q", test.arg, fe.Arg)
			case test.flag == "" && fe.Flag != nil:
				t.Errorf("expected no flag, got: %s", fe.Flag.Name)
			case test.flag != "" && (fe.Flag == nil || fe.Flag.Name != test.flag):
				t.Errorf("expected flag %s, got: %v", test.flag, fe.Flag)
			case fe.Value != test.value:
				t.Errorf("expected value %q, got: %q", test.value, fe.Value)
			case !slices.Equal(fe.Matches, test.matches):
				t.Errorf("expected matches %q, got: %q", test.matches, fe.Matches)
			case err.Error() != test.text:
				t.Errorf("expected %q, got: %q", test.text, err.Error())
			}
		})
	}
}

func TestFlagErrorCause(t *testing.T) {
	_, _, err := getoptRun(t, ss(`-n//x`), getoptOpts()...)
	var ne *strconv.NumError
	if !errors.As(err, &ne) || ne.Num != "x" {
		t.Errorf("expected a *strconv.NumError for %q, got: %v", "x", err)
	}
	// an error of a hook func is an invalid value
	errHook := errors.New("bad hook")
	_, _, err = getoptRun(t, ss(`--hook//x`), Usage("app", "an app"), Flags().Var("hook", "a hook", HookT, Default(func(*Context, string) error { return errHook })))
	var fe *FlagError
	switch {
	case !errors.As(err, &fe):
		t.Fatalf("expected a *FlagError, got: %v", err)
	case fe.Kind != ErrInvalidValue:
		t.Errorf("expected kind %v, got: %v", ErrInvalidValue, fe.Kind)
	case !errors.Is(err, errHook):
		t.Errorf("expected errors.Is to find the error of the hook, got: %v", err)
	}
}

func TestGetopt(t *testing.T) {
	tests := []struct {
		name string
		args []string
		opts []Option
		vars []string
		rest []string
		kind error
		text string
	}{
		// long flags
		{"bool with a value", ss(`--verbose=1`), nil, nil, nil, ErrUnexpectedArgument, "--verbose: unexpected argument"},
		{"bool with an empty value", ss(`--verbose=`), nil, nil, nil, ErrUnexpectedArgument, "--verbose: unexpected argument"},
		{"count with a value", ss(`--level=2`), nil, nil, nil, ErrUnexpectedArgument, "--level: unexpected argument"},
		{"bool", ss(`--verbose`), nil, ss(`verbose=true`), nil, nil, ""},
		{"negated bool", ss(`--no-verbose`), []Option{NegateBools()}, ss(`verbose=false`), nil, nil, ""},
		{"optional value", ss(`--color=always`), nil, ss(`color=always`), nil, nil, ""},
		{"optional value as the next word", ss(`--color//always`), nil, ss(`color=auto`), ss(`always`), nil, ""},
		{"value after an equal", ss(`--lines=5`), nil, ss(`lines=5`), nil, nil, ""},
		{"value as the next word", ss(`--lines//5`), nil, ss(`lines=5`), nil, nil, ""},
		{"prefix with a value", ss(`--verb=1`), []Option{Abbrev()}, nil, nil, ErrUnexpectedArgument, "--verb: unexpected argument"},
		// short flags
		{"equal as a value", ss(`-d=`), nil, ss(`delimiter==`), nil, nil, ""},
		{"equal before a value", ss(`-d=,`), nil, ss(`delimiter==,`), nil, nil, ""},
		{"equal before an int", ss(`-n=5`), nil, nil, nil, ErrInvalidValue, `-n: invalid value: strconv.ParseInt: parsing "=5": invalid syntax`},
		{"value in the word", ss(`-n5`), nil, ss(`lines=5`), nil, nil, ""},
		{"equal after a bool", ss(`-v=`), nil, nil, nil, ErrUnknownFlag, "-=: unknown flag"},
		{"equal after a cluster", ss(`-v1=`), nil, nil, nil, ErrUnknownFlag, "-=: unknown flag"},
		{"optional value in the word", ss(`-calways`), nil, ss(`color=always`), nil, nil, ""},
		{"optional value after a cluster", ss(`-vcalways`), nil, ss(`color=always//verbose=true`), nil, nil, ""},
		{"optional value with an equal", ss(`-c=always`), nil, ss(`color==always`), nil, nil, ""},
		{"optional value at the end of the word", ss(`-c//always`), nil, ss(`color=auto`), ss(`always`), nil, ""},
		{"count", ss(`-lll//-l`), nil, ss(`level=4`), nil, nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			vars, rest, err := getoptRun(t, test.args, getoptOpts(append(test.opts, Getopt())...)...)
			switch {
			case test.kind == nil && err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case test.kind != nil && !errors.Is(err, test.kind):
				t.Fatalf("expected error %v, got: %v", test.kind, err)
			case test.kind != nil && err.Error() != test.text:
				t.Errorf("expected %q, got: %q", test.text, err.Error())
			case test.kind != nil:
				return
			}
			if !slices.Equal(vars, test.vars) {
				t.Errorf("expected vars %q, got: %q", test.vars, vars)
			}
			if !slices.Equal(rest, test.rest) {
				t.Errorf("expected args %q, got: %q", test.rest, rest)
			}
		})
	}
}

func TestGetoptOff(t *testing.T) {
	// without Getopt, a flag reads as before
	tests := []struct {
		args []string
		vars []string
	}{
		{ss(`--verbose=1`), ss(`verbose=true`)},
		{ss(`--verbose=false`), ss(`verbose=false`)},
		{ss(`-d=`), ss(`delimiter=`)},
		{ss(`-n=5`), ss(`lines=5`)},
		{ss(`-v=1`), ss(`verbose=true`)},
		{ss(`-c=always`), ss(`color=always`)},
	}
	for _, test := range tests {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			vars, _, err := getoptRun(t, test.args, getoptOpts()...)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if !slices.Equal(vars, test.vars) {
				t.Errorf("expected vars %q, got: %q", test.vars, vars)
			}
		})
	}
}

func TestGetoptSub(t *testing.T) {
	_, _, err := getoptRun(t, ss(`sub//--all=1`),
		Usage("app", "an app"),
		Getopt(),
		Sub(Usage("sub", "a sub"), Flags().Bool("all", "all")),
	)
	if !errors.Is(err, ErrUnexpectedArgument) {
		t.Errorf("expected the sub command to inherit Getopt, got: %v", err)
	}
	tests := []struct {
		name string
		opts []Option
	}{
		{"both on the root", []Option{Getopt(), LetterClusters()}},
		{"LetterClusters after a sub with Getopt", []Option{Sub(Usage("sub", "a sub"), Getopt()), LetterClusters()}},
		{"Getopt after a sub with LetterClusters", []Option{Sub(Usage("sub", "a sub"), LetterClusters()), Getopt()}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewCommand(append([]Option{Usage("app", "an app")}, test.opts...)...)
			if !errors.Is(err, ErrInvalidValue) || !strings.Contains(err.Error(), "Getopt") {
				t.Errorf("expected ErrInvalidValue for Getopt, got: %v", err)
			}
		})
	}
}

func TestNumberWords(t *testing.T) {
	// head takes -5 and -5c only as the first word, and nice takes -10 in
	// any place
	head := func(i int, word string) ([]string, bool) {
		switch {
		case i != 0 || word[0] != '-':
			return nil, false
		case strings.HasSuffix(word, "c"):
			return []string{"--context", word[1 : len(word)-1]}, true
		}
		return []string{"-n", word[1:]}, true
	}
	tail := func(_ int, word string) ([]string, bool) {
		return []string{"-n", word}, true
	}
	tests := []struct {
		name string
		args []string
		f    func(int, string) ([]string, bool)
		vars []string
		rest []string
		kind error
	}{
		{"first word", ss(`-5`), head, ss(`lines=5`), nil, nil},
		{"first word with a suffix", ss(`-5c//a`), head, ss(`context=5`), ss(`a`), nil},
		{"first word and a flag", ss(`-5//-v`), head, ss(`lines=5//verbose=true`), nil, nil},
		{"not the first word", ss(`-v//-5`), head, nil, nil, ErrUnknownFlag},
		{"a value", ss(`-n//-5`), head, ss(`lines=-5`), nil, nil},
		{"a value in the word", ss(`-n-5`), head, ss(`lines=-5`), nil, nil},
		{"after --", ss(`--//-5`), head, nil, ss(`-5`), nil},
		{"plus", ss(`+3//a`), tail, ss(`lines=3`), ss(`a`), nil},
		{"a later word", ss(`+3//-7`), tail, ss(`lines=-7`), nil, nil},
		{"no func", ss(`-5`), nil, nil, nil, ErrUnknownFlag},
		{"no func and a plus", ss(`+3`), nil, nil, ss(`+3`), nil},
		{"a letter", ss(`-v`), tail, ss(`verbose=true`), nil, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := getoptOpts()
			if test.f != nil {
				opts = append(opts, NumberWords(test.f))
			}
			vars, rest, err := getoptRun(t, test.args, opts...)
			switch {
			case test.kind == nil && err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case test.kind != nil && !errors.Is(err, test.kind):
				t.Fatalf("expected error %v, got: %v", test.kind, err)
			case test.kind != nil:
				return
			}
			if !slices.Equal(vars, test.vars) {
				t.Errorf("expected vars %q, got: %q", test.vars, vars)
			}
			if !slices.Equal(rest, test.rest) {
				t.Errorf("expected args %q, got: %q", test.rest, rest)
			}
		})
	}
}

func TestNumberWordsPlace(t *testing.T) {
	// a word from the func that a flag takes as its value does not change
	// the place of a later word
	tests := []struct {
		name  string
		args  []string
		words []string
		calls []string
	}{
		{"the place of each word", ss(`-1//-v//-2//x//-3`), ss(`-l`), ss(`0 -1//2 -2//4 -3`)},
		{"a flag takes a word from the func", ss(`-1//-v//-2`), ss(`-n//7`), ss(`0 -1//2 -2`)},
		{"a flag takes the next word", ss(`-1//-2//-3`), ss(`-n`), ss(`0 -1//2 -3`)},
		{"the words from the func are not passed to it", ss(`-1`), ss(`-l//-2`), ss(`0 -1`)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			f := func(i int, word string) ([]string, bool) {
				calls = append(calls, strconv.Itoa(i)+" "+word)
				return test.words, true
			}
			// a parse can fail at the end, and the calls before it count
			_, _, _ = getoptRun(t, test.args, getoptOpts(NumberWords(f))...)
			if !slices.Equal(calls, test.calls) {
				t.Errorf("expected calls %q, got: %q", test.calls, calls)
			}
		})
	}
}

func TestNumberWordsSub(t *testing.T) {
	f := func(_ int, word string) ([]string, bool) {
		return []string{"--count", word[1:]}, true
	}
	var count int
	err := RunError(context.Background(),
		Usage("app", "an app"),
		NumberWords(f),
		Sub(
			Usage("sub", "a sub"),
			Flags().Int("count", "the count", Bind(&count)),
			Exec(func() {}),
		),
		Args("sub", "-7"),
	)
	if err != nil || count != 7 {
		t.Errorf("expected the sub command to inherit NumberWords, got: %d, %v", count, err)
	}
}

func TestSoleArg(t *testing.T) {
	tests := []struct {
		name string
		args []string
		out  string
		rest []string
		kind error
	}{
		{"help", ss(`--help`), "help\n", nil, nil},
		{"short help", ss(`-h`), "help\n", nil, nil},
		{"version", ss(`--version`), "version\n", nil, nil},
		{"help and an arg", ss(`--help//x`), "", ss(`--help//x`), nil},
		{"an arg and help", ss(`x//--help`), "", ss(`x//--help`), nil},
		{"two flags", ss(`--help//--version`), "", ss(`--help//--version`), nil},
		{"a flag and help", ss(`-v//--help`), "", ss(`--help`), nil},
		{"short help and a flag", ss(`-h//-v`), "", ss(`-h`), nil},
		{"help with a value", ss(`--help=x`), "", nil, ErrUnknownFlag},
		{"a prefix of help", ss(`--he`), "", nil, ErrUnknownFlag},
		{"help in a cluster", ss(`-vh`), "", nil, ErrUnknownFlag},
		{"after --", ss(`--//--help`), "", ss(`--help`), nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var rest []string
			err := RunError(context.Background(),
				Usage("true", "do nothing"),
				Abbrev(),
				Flags().
					Hook("help", "write help", func(ctx *Context) error {
						_, _ = ctx.Stdout.Write([]byte("help\n"))
						return ErrExit
					}, Short("h"), SoleArg()).
					Hook("version", "write the version", func(ctx *Context) error {
						_, _ = ctx.Stdout.Write([]byte("version\n"))
						return ErrExit
					}, SoleArg(), Short("V")).
					Bool("verbose", "write more", Short("v")),
				Exec(func(_ context.Context, v []string) { rest = v }),
				Args(test.args...),
				Pipe(nil, &stdout, &stdout),
			)
			switch {
			case test.kind == nil && err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case test.kind != nil && !errors.Is(err, test.kind):
				t.Fatalf("expected error %v, got: %v", test.kind, err)
			case test.kind != nil:
				return
			}
			if s := stdout.String(); s != test.out {
				t.Errorf("expected %q, got: %q", test.out, s)
			}
			if !slices.Equal(rest, test.rest) {
				t.Errorf("expected args %q, got: %q", test.rest, rest)
			}
		})
	}
}

func TestSoleArgHelp(t *testing.T) {
	// Help passes SoleArg to its flag
	for _, test := range []struct {
		args []string
		help bool
	}{
		{ss(`--help`), true},
		{ss(`--help//x`), false},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			var stdout bytes.Buffer
			var ran bool
			err := RunError(context.Background(),
				Usage("true", "do nothing"),
				Help(SoleArg()),
				Exec(func() { ran = true }),
				Args(test.args...),
				Pipe(nil, &stdout, &stdout),
			)
			switch {
			case err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case test.help && (ran || !strings.Contains(stdout.String(), "Usage:")):
				t.Errorf("expected help, got: %q", stdout.String())
			case !test.help && !ran:
				t.Errorf("expected the command to run")
			}
		})
	}
	args := struct {
		Help bool `ox:"show help,solearg"`
	}{}
	err := RunError(context.Background(), Usage("app", "an app"), From(&args), Exec(func() {}), Args("--help", "x"))
	if err != nil || args.Help {
		t.Errorf("expected the tag option solearg, got: %t, %v", args.Help, err)
	}
	if _, err := NewFlag("x", "x", BoolT, Negatable(true), SoleArg()); !errors.Is(err, ErrInvalidValue) {
		t.Errorf("expected ErrInvalidValue for a negated form, got: %v", err)
	}
}

func TestFlagErrorGetopt(t *testing.T) {
	tests := []struct {
		name string
		args []string
		exp  string
		ok   bool
	}{
		{"unknown short", ss(`-z`), "invalid option -- 'z'", true},
		{"unknown short in a cluster", ss(`-vz`), "invalid option -- 'z'", true},
		{"unknown long", ss(`--foo`), "unrecognized option '--foo'", true},
		{"unknown long with a value", ss(`--foo=x`), "unrecognized option '--foo=x'", true},
		{"missing short", ss(`-n`), "option requires an argument -- 'n'", true},
		{"missing long", ss(`--lines`), "option '--lines' requires an argument", true},
		{"missing long by a prefix", ss(`--lin`), "option '--lines' requires an argument", true},
		{"unexpected", ss(`--verbose=1`), "option '--verbose' doesn't allow an argument", true},
		{"unexpected by a prefix", ss(`--verb=1`), "option '--verbose' doesn't allow an argument", true},
		{"ambiguous", ss(`--co`), "option '--co' is ambiguous; possibilities: '--color' '--context'", true},
		{"ambiguous with a value", ss(`--co=x`), "option '--co=x' is ambiguous; possibilities: '--color' '--context'", true},
		{"invalid value", ss(`-n//x`), "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := getoptRun(t, test.args, getoptOpts(Getopt(), Abbrev())...)
			var fe *FlagError
			if !errors.As(err, &fe) {
				t.Fatalf("expected a *FlagError, got: %v", err)
			}
			s, ok := fe.Getopt()
			if s != test.exp || ok != test.ok {
				t.Errorf("expected %q %t, got: %q %t", test.exp, test.ok, s, ok)
			}
		})
	}
}
