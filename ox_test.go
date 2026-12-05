package ox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
)

func TestSuggestions(t *testing.T) {
	for i, test := range []struct {
		args []string
		exp  string
	}{
		{
			ss(`subfoo`), `error: unknown command "subfoo" for "cmd"`,
		},
		{
			ss(`on`), `error: unknown command "on" for "cmd"

Did you mean this?
  one
`,
		},
		{
			ss(`remove`), `error: unknown command "remove" for "cmd"

Did you mean this?
  one
`,
		},
		{
			ss(`rmove`), `error: unknown command "rmove" for "cmd"

Did you mean this?
  one
`,
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			var code int
			c := testContext(t, &code, test.args...)
			err := c.Run(context.Background())
			if err == nil {
				t.Fatalf("expected non-nil error")
			}
			if !c.Handler(err) {
				t.Fatalf("expected Handler to return true")
			}
			if code == 0 {
				t.Fatalf("expected Handler to set non-zero code")
			}
			if s := strings.TrimSuffix(c.Stderr.(*bytes.Buffer).String(), "\n"); s != test.exp {
				t.Errorf("\nexpected:\n%s\ngot:\n%s", test.exp, s)
			}
		})
	}
}

// TestWrap holds that each line of the wrapped text ends inside the width,
// with the prefix, unless a word is wider.
func TestWrap(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		width  int
		prefix int
		exp    string
	}{
		{"empty", "  ", 20, 4, ""},
		{"one line", "a b c", 20, 4, "a b c"},
		{"no prefix", "aaa bbb ccc ddd", 8, 0, "aaa bbb\nccc ddd"},
		{"prefix", "aaa bbb ccc ddd eee", 12, 4, "aaa bbb\n    ccc ddd\n    eee"},
		{"exact", "aaaa bbb", 12, 4, "aaaa bbb"},
		{"one over", "aaaa bbbb", 12, 4, "aaaa\n    bbbb"},
		{"wide word", "a bbbbbbbbbbbb c", 10, 4, "a\n    bbbbbbbbbbbb\n    c"},
		{"spaces", "  a   b  ", 20, 4, "a b"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := Wrap(test.s, test.width, test.prefix)
			if s != test.exp {
				t.Errorf("expected %q, got: %q", test.exp, s)
			}
			for i, line := range strings.Split(s, "\n") {
				if i == 0 {
					line = strings.Repeat(" ", test.prefix) + line
				}
				if len(line) > test.width && !strings.Contains(line, "bbbbbbbbbbbb") {
					t.Errorf("expected at most %d columns, got %d: %q", test.width, len(line), line)
				}
			}
		})
	}
}

func TestLdist(t *testing.T) {
	tests := []struct {
		a   string
		b   string
		exp int
	}{
		{"", "", 0},
		{"", "a", 1},
		{"ab", "aa", 1},
		{"ab", "aaa", 2},
		{"ab", "ba", 2},
		{"a very long string that is meant to exceed", "another very long string that is meant to exceed", 6},
		{"bar", "br", 1},
		{"bbb", "a", 3},
		{"book", "back", 2},
		{"br", "bar", 1},
		{"distance", "difference", 5},
		{"fod", "Food", 1},
		{"foo", "", 3},
		{"foo", "bar", 3},
		{"foo", "Food", 1},
		{"Hafþór Júlíus Björnsson", "Hafþor Julius Bjornsson", 4},
		{"", "hello", 5},
		{"hello", "hello", 0},
		{"kitten", "sitting", 3},
		{"levenshtein", "frankenstein", 6},
		{"mississippi", "swiss miss", 8},
		{"resume and cafe", "resumé and café", 2},
		{"resume and cafe", "resumes and cafes", 2},
		{"resumé and café", "resumés and cafés", 2},
		{"rosettacode", "raisethysword", 8},
		{"saturday", "sunday", 3},
		{"sitten", "sittin", 1},
		{"sittin", "sitting", 1},
		{"sleep", "fleeting", 5},
		{"stop", "tops", 2},
		{"test", "t", 3},
		{"།་གམ་འས་པ་་མ།", "།་གམའས་པ་་མ", 2},
		{"こんにちは", "こんちは", 1},
		{"👀😀", "😀", 1},
	}
	for _, test := range tests {
		t.Run(test.a+"::"+test.b, func(t *testing.T) {
			a, b := []rune(strings.ToLower(test.a)), []rune(strings.ToLower(test.b))
			if i := Ldist(a, b); i != test.exp {
				t.Errorf("expected %d, got: %d", test.exp, i)
			}
			if i := Ldist(b, a); i != test.exp {
				t.Errorf("expected %d, got: %d", test.exp, i)
			}
		})
	}
}

func TestEmitExitError(t *testing.T) {
	if isTinyGo {
		t.Log("skipping: tinygo incompatible")
		return
	}
	code := new(int)
	c := testContext(t, code)
	c.Exec = testExitError(t)
	c.EmitExecExitError = true
	err := c.Run(context.Background())
	if err == nil {
		t.Fatal("expected non-nil error")
	}
	switch ok := c.Handler(err); {
	case !ok:
		t.Errorf("expected to continue")
	case *code == 0, *code == 1:
		t.Errorf("expected error code != 0 and error code != 1, got: %d", *code)
	}
	t.Logf("err: %v, code: %d", err, *code)
	stdout, ok := c.Stdout.(*bytes.Buffer)
	if !ok {
		t.Fatal("expected *bytes.Buffer")
	}
	if s := stdout.String(); s != "" {
		t.Errorf("expected no output, got: %q", s)
	}
	stderr, ok := c.Stderr.(*bytes.Buffer)
	if !ok {
		t.Fatal("expected *bytes.Buffer")
	}
	if s, exp := stderr.String(), "error: (my error): exit status 2: expr: division by zero\n"; s != exp {
		t.Errorf("expected %q, got: %q", exp, s)
	}
}

func testContext(t *testing.T, code *int, args ...string) *Context {
	t.Helper()
	cmd := testCommand(t)
	cmd.Exec = nil
	c := &Context{
		Exit: func(c int) {
			*code = c
		},
		Panic: func(v any) {
			t.Fatalf("context panic: %v", v)
		},
		Root:   cmd,
		Stdout: new(bytes.Buffer),
		Stderr: new(bytes.Buffer),
		Args:   args,
		Vars:   make(Vars),
	}
	c.Handler = DefaultErrorHandler(c)
	if err := c.Parse(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	return c
}

// testExitError is a command that when executed always returns [exec.ExitError].
func testExitError(t *testing.T) *Command {
	t.Helper()
	cmd, err := NewCommand(Exec(func(ctx context.Context) error {
		c := exec.CommandContext(ctx, "expr", "1", "/", "0")
		buf, err := c.Output()
		t.Logf("command output %q", string(buf))
		if err != nil {
			t.Logf("error: %v (%T)", err, err)
			if e := new(exec.ExitError); errors.As(err, &e) {
				t.Logf("  exec.ExitError.Stderr: %q", string(e.Stderr))
			}
		}
		return fmt.Errorf("(my error): %w", err)
	}))
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	return cmd
}

// TestRunError holds that RunError returns each error and writes none, and
// returns nil when help or the version stops the run. A run that exits stops
// the test.
// TestVersionPlaceholder runs a program built with a version in the build
// info, as with go install, and with none, as with go run. The test is not
// parallel, because it replaces readBuildInfo.
func TestVersionPlaceholder(t *testing.T) {
	orig := readBuildInfo
	t.Cleanup(func() { readBuildInfo = orig })
	tests := []struct {
		name  string
		build string
		opt   CommandOption
		ver   string
		out   string
	}{
		{"go install, placeholder", "v0.8.1", VersionString("0.0.0-dev"), "v0.8.1", "app 0.8.1\n"},
		{"go install, empty", "v0.8.1", VersionString(""), "v0.8.1", "app 0.8.1\n"},
		{"go install, no version", "v0.8.1", nil, "", "app 0.8.1\n"},
		{"go install, app name", "v0.8.1", AppNameVersion("app", "0.0.0-dev"), "v0.8.1", "app 0.8.1\n"},
		{"ldflags", "v0.8.1", VersionString("0.8.2"), "0.8.2", "app 0.8.2\n"},
		{"checkout", "v0.8.2-0.20261206010203-0123456789ab+dirty", VersionString("0.0.0-dev"), "v0.8.2-0.20261206010203-0123456789ab+dirty", "app 0.8.2-0.20261206010203-0123456789ab+dirty\n"},
		{"go run, placeholder", "(devel)", VersionString("0.0.0-dev"), "0.0.0-dev", "app 0.0.0-dev\n"},
		{"go run, empty", "(devel)", VersionString(""), "", "app (devel)\n"},
		{"go run, no version", "", nil, "", "app (devel)\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			readBuildInfo = func() (*debug.BuildInfo, bool) {
				return &debug.BuildInfo{Main: debug.Module{Path: "example.com/app", Version: test.build}}, true
			}
			opts := []Option{Usage("app", "an app"), Version()}
			if test.opt != nil {
				opts = append(opts, test.opt)
			}
			ctx, err := NewContext(append(opts, Args("--version"))...)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if ctx.Root.Version != test.ver {
				t.Errorf("expected version %q, got: %q", test.ver, ctx.Root.Version)
			}
			var stdout bytes.Buffer
			if err := RunError(context.Background(), append(opts, Args("--version"), Pipe(nil, &stdout, &stdout))...); err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if s := stdout.String(); s != test.out {
				t.Errorf("expected %q, got: %q", test.out, s)
			}
		})
	}
}

func TestRunError(t *testing.T) {
	errFail := errors.New("fail")
	tests := []struct {
		name string
		args []string
		exp  error
		out  string
	}{
		{"run", []string{"a"}, nil, "args: [a]\n"},
		{"exec error", []string{"fail"}, errFail, ""},
		{"unknown flag", []string{"--nope"}, ErrUnknownFlag, ""},
		{"too many args", []string{"a", "b"}, ErrInvalidArgCount, ""},
		{"help", []string{"--help"}, nil, "app an app\n\nUsage:\n  app [flags] [args]\n\nFlags:\n  -v, --version   show version, then exit\n  -h, --help      show help, then exit\n"},
		{"version", []string{"--version"}, nil, "app 1.2.3\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			err := RunError(
				context.Background(),
				Usage("app", "an app"),
				VersionString("1.2.3"),
				Version(),
				Help(),
				ValidArgs(0, 1),
				Exec(func(_ context.Context, args []string) error {
					if len(args) != 0 && args[0] == "fail" {
						return errFail
					}
					fmt.Fprintln(&stdout, "args:", args)
					return nil
				}),
				Args(test.args...),
				Pipe(nil, &stdout, &stderr),
			)
			switch {
			case test.exp == nil && err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case !errors.Is(err, test.exp):
				t.Fatalf("expected error %v, got: %v", test.exp, err)
			case stderr.Len() != 0:
				t.Errorf("expected nothing on standard error, got: %q", stderr.String())
			case stdout.String() != test.out:
				t.Errorf("expected %q, got: %q", test.out, stdout.String())
			}
		})
	}
}
