// Package ox is a minimal dependency Go (and TinyGo compatible) command-line
// flag and argument parsing library.
//
// The website of ox, https://ox.xoxo.sh, has guides, examples with their
// output, and guides to move a program from cobra, viper, urfave/cli or kong
// to ox.
package ox

//go:generate stringer -type OnErr

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/xo/ox/strcase"
	"github.com/xo/ox/text"
)

var (
	// DefaultContext is the default [context.Context].
	DefaultContext = context.Background()
	// DefaultStructTagName is the default struct tag name used in
	// [From]/[FlagsFrom] and other funcs.
	DefaultStructTagName = "ox"
	// DefaultLayout is the default timestamp layout used for formatting and
	// parsing [Time] values.
	DefaultLayout = time.RFC3339
	// DefaultStripGoTestFlags when enabled strips Go's `-test.` prefix'd
	// flags.
	DefaultStripGoTestFlags = true
	// DefaultWrapWidth is the default wrap width.
	DefaultWrapWidth = 95
	// DefaultWrapTo wraps a line of text, split into sections by "\n\n", using
	// [Wrap], emitting the output to a writer.
	DefaultWrapTo = func(w io.StringWriter, s string, wrapWidth, prefixWidth int) {
		for i, line := range strings.Split(s, "\n\n") {
			if i != 0 {
				_, _ = w.WriteString("\n\n")
				_, _ = w.WriteString(strings.Repeat(" ", prefixWidth))
			}
			_, _ = w.WriteString(Wrap(line, wrapWidth, prefixWidth))
		}
	}
	// DefaultWidth returns the width of a string used by [Wrap].
	DefaultWidth = func(s string) int {
		return len(s)
	}
	// DefaultFlagNameMapper is the default flag name mapper.
	DefaultFlagNameMapper = func(s string) string {
		return strings.ReplaceAll(strcase.CamelToSnake(s), "_", "-")
	}
	// DefaultVersionTrimPrefix is used by [DefaultVersionMapper] to trim the
	// `v` prefix on build version.
	DefaultVersionTrimPrefix = true
	// DefaultVersionPlaceholder is the version that a program declares and
	// sets at build time, such as with `-ldflags -X main.version=1.2.3`. When
	// the version of a command is empty or the placeholder, [VersionString],
	// [AppNameVersion] and [DefaultVersion] use [BuildVersion] in its place.
	// So a program built with `go install` writes the version of its module.
	DefaultVersionPlaceholder = "0.0.0-dev"
	// DefaultVersion is the default version func.
	DefaultVersion = func(ctx *Context) error {
		var name string
		if ctx != nil && ctx.Root != nil {
			name = ctx.Root.Name
		}
		var ver string
		switch {
		case ctx != nil && ctx.Exec != nil && ctx.Exec.Version != "":
			ver = ctx.Exec.Version
		case ctx != nil && ctx.Root != nil:
			ver = ctx.Root.Version
		}
		name, ver = DefaultVersionMapper(name, cmp.Or(versionOf(ver), "(devel)"))
		var w io.Writer
		if ctx != nil {
			w = ctx.Stdout
		}
		if w == nil {
			w = os.Stdout
		}
		_, _ = fmt.Fprintln(w, name, ver)
		return ErrExit
	}
	// DefaultVersionMapper maps the passed name, version.
	DefaultVersionMapper = func(name, ver string) (string, string) {
		if name == "" {
			name = filepath.Base(os.Args[0])
			if runtime.GOOS == "windows" && strings.HasSuffix(strings.ToLower(name), ".exe") {
				name = name[:len(name)-4]
			}
		}
		if DefaultVersionTrimPrefix && regexp.MustCompile(`^v[0-9]+\.`).MatchString(ver) {
			ver = strings.TrimPrefix(ver, "v")
		}
		return name, ver
	}
	// DefaultContinueHandler is the default continue handler used by
	// [Run]/[RunContext].
	DefaultContinueHandler = func(ctx *Context) func(*Command, error) bool {
		var onErr OnErr
		if ctx != nil {
			onErr = ctx.OnErr
		}
		return func(cmd *Command, err error) bool {
			if cmd != nil {
				onErr = cmd.OnErr
			}
			return err == nil || onErr == OnErrContinue
		}
	}
	// DefaultEmitExecExitError toggles emitting captured stderr output from
	// [exec.ExitError] to the [Context.Stderr].
	DefaultEmitExecExitError = false
	// DefaultErrorHandler is the default error handler used by
	// [Run]/[RunContext].
	DefaultErrorHandler = func(ctx *Context) func(error) bool {
		return func(err error) bool {
			switch {
			case errors.Is(err, ErrExit):
			case ctx.OnErr == OnErrContinue:
				return false
			case ctx.OnErr == OnErrExit:
				var w io.Writer = os.Stderr
				if ctx.Stderr != nil {
					w = ctx.Stderr
				}
				// error code
				code := 1
				if v, ok := err.(interface{ ErrorCode() int }); ok {
					code = v.ErrorCode()
				}
				// build error message
				var sb strings.Builder
				_, _ = sb.WriteString(strings.TrimRightFunc(err.Error(), unicode.IsSpace))
				if e, ok := asExitError(err); ok && ctx.EmitExecExitError && len(e.Stderr) != 0 {
					code = e.ExitCode()
					if b := bytes.TrimRightFunc(e.Stderr, unicode.IsSpace); len(b) != 0 {
						sb.WriteString(": ")
						sb.Write(b)
					}
				}
				// emit error message
				_, _ = fmt.Fprintf(w, text.ErrorMessage, sb.String())
				if v, ok := err.(interface{ ErrorDetails() string }); ok {
					_, _ = fmt.Fprint(w, v.ErrorDetails())
				}
				ctx.Exit(code)
			case ctx.OnErr == OnErrPanic:
				ctx.Panic(err)
			}
			return true
		}
	}
	// DefaultSuggestionsEnabled sets whether suggestions are given for the
	// name of an unknown command or an unknown long flag.
	DefaultSuggestionsEnabled = true
	// DefaultMaxDist is the default maximum Levenshtein distance for
	// suggestions and for the corrections of completion. 0 turns off the
	// distance match. [MaxDist] changes it for one command.
	DefaultMaxDist = 2
	// DefaultFoldCase when true makes suggestions, and the completion of
	// command and flag names, compare names without case. The parse of a
	// command name always compares with case. Set it to false to compare
	// with case.
	DefaultFoldCase = true
	// DefaultNegatePrefix is the prefix of the negated form of a bool flag,
	// such as `--no-debug` for `--debug`, when [NegateBools] gets no prefix
	// and for a flag with [Negatable].
	DefaultNegatePrefix = "no"
	// DefaultFlagWidth is the default minimum flag width. Does not include the
	// padding.
	DefaultFlagWidth = 0
	// DefaultCommandWidth is the default minimum command width.
	DefaultCommandWidth = 6
	// DefaultCompTemplates are the default completion templates.
	DefaultCompTemplates = templates
	// DefaultCompName is the name for the completion script hook.
	DefaultCompName = "__complete"
	// DefaultCompNameNoDesc is the name for the completion script hook without
	// descriptions.
	DefaultCompNameNoDesc = "__completeNoDesc"
	// DefaultCompEnvNoDescName is the name for the environment variable for
	// disabling completion descriptions.
	DefaultCompEnvNoDescName = "COMPLETION_DESCRIPTIONS"
	// DefaultCompActiveHelpSuffix is the suffix of the environment variable
	// that turns off ActiveHelp for a program, such as APP_ACTIVE_HELP=0.
	DefaultCompActiveHelpSuffix = "_ACTIVE_HELP"
	// DefaultCompActiveHelpMarker starts a completion that is a line of
	// ActiveHelp, which the completion scripts show as help and not as a
	// completion. See [NewActiveHelp].
	DefaultCompActiveHelpMarker = "_activeHelp_ "
	// DefaultCompWrite is the default completion write func, that writes the
	// completion script from the passed template.
	DefaultCompWrite = func(ctx *Context, cmd *Command, noDescriptions bool, shell, templ string) error {
		rootName := cmd.RootName()
		varName := regexp.MustCompile(`[^A-Za-z0-9_]`).ReplaceAllString(rootName, "_")
		activeHelp := compActiveHelpVar(rootName)
		compName := DefaultCompName
		if noDescriptions {
			compName = DefaultCompNameNoDesc
		}
		_, _ = fmt.Fprintf(
			ctx.Stdout,
			templ,
			rootName,
			varName,
			compName,
			activeHelp,
		)
		return ErrExit
	}
	// DefaultComp is the default completion func.
	DefaultComp = func(ctx *Context) error {
		noDescriptions := ctx.Args[0] == DefaultCompNameNoDesc
		for _, name := range []string{ctx.Root.Name + "_" + DefaultCompEnvNoDescName, DefaultCompEnvNoDescName} {
			if s := os.Getenv(name); s != "" {
				if b, err := asBool(s); err == nil {
					noDescriptions = !b
				}
			}
		}
		// the scripts discard standard error, and read the directive
		comps, dir, err := ctx.Comps()
		if err != nil {
			_, _ = fmt.Fprintf(ctx.Stderr, text.ErrorMessage, err)
		}
		if os.Getenv(compActiveHelpVar(ctx.Root.Name)) == "0" {
			comps = slices.DeleteFunc(comps, isActiveHelp)
		}
		for _, comp := range comps {
			if !noDescriptions && comp.Usage != "" {
				_, _ = fmt.Fprintln(ctx.Stdout, comp.Name+"\t"+comp.Usage)
			} else {
				_, _ = fmt.Fprintln(ctx.Stdout, comp.Name)
			}
		}
		_, _ = fmt.Fprintf(ctx.Stdout, ":%d\n", dir)
		return ErrExit
	}
	// DefaultStripTestFlags strips flags starting with `-test.` from args.
	DefaultStripTestFlags = func(args []string) []string {
		if !DefaultStripGoTestFlags {
			return args
		}
		var v []string
		for i := 0; i < len(args); i++ {
			switch hasPrefix := strings.HasPrefix(args[i], "-test."); {
			case hasPrefix && !strings.Contains(args[i], "="):
				i++
				continue
			case hasPrefix:
				continue
			}
			v = append(v, args[i])
		}
		return v
	}
	// DefaultSizePrec is the default [Size] display precision.
	DefaultSizePrec = -2
	// DefaultRatePrec is the default [Rate] display precision.
	DefaultRatePrec = -2
	// DefaultRateUnit is the default [Rate] unit used to display the rate, if
	// none is specified or when precision is negative.
	DefaultRateUnit = time.Second
)

// RunContext creates a [Context] and builds a execution [Context] and root
// [Command] based on the passed options. Accepts any [ContextOption],
// [CommandOption] or [CommandFlagOption]. After building a execution [Context]
// and root [Command], either [os.Args] or the provided [Args] will be
// [Parse]'d and validated.
//
// After args have been parsed and validated, [Context] will have its
// [Context.Exec] set to either the root command, or to the user's requested
// command. The determined [Command.Exec] will be executed, or if it was not
// set, then the [Command.Help]'s will be written to the [Context.Stdout].
func RunContext(ctx context.Context, opts ...Option) {
	// build context
	c, err := NewContext(opts...)
	if err != nil && c.Handler(err) {
		return
	}
	// parse
	if err = c.Parse(); err != nil && c.Handler(err) {
		return
	}
	// validate
	if err = c.Validate(); err != nil && c.Handler(err) {
		return
	}
	// execute
	if err = c.Run(ctx); err != nil && c.Handler(err) {
		return
	}
}

// Run creates and builds the execution [Context] based on the passed
// [Option]s. Accepts any [ContextOption], [CommandOption] or
// [CommandFlagOption]. After building a execution [Context] and root
// [Command], either [os.Args] or the provided [Args] will be [Parse]'d and
// validated.
//
// After args have been parsed and validated, [Context] will have its
// [Context.Exec] set to either the root command, or to the user's requested
// command. The determined [Command.Exec] will be executed, or if it was not
// set, then the [Command.Help]'s will be written to the [Context.Stdout].
//
// See [RunContext] to pass a [context.Context] to the executed command, or set
// the [DefaultContext].
func Run(opts ...Option) {
	RunContext(DefaultContext, opts...)
}

// RunError creates a [Context] from the options, as [RunContext] does, then
// parses, validates and runs the command. It returns the first error, and
// does not write it, exit or panic, whatever [Context.OnErr] is. So the
// program chooses the message and the exit status. When help, the version or
// a completion stops the run with [ErrExit], RunError returns nil.
func RunError(ctx context.Context, opts ...Option) error {
	c, err := NewContext(opts...)
	if err == nil {
		err = c.Parse()
	}
	if err == nil {
		err = c.Validate()
	}
	if err == nil {
		err = c.Run(ctx)
	}
	if errors.Is(err, ErrExit) {
		return nil
	}
	return err
}

// AppFrom runs the program that v describes, as [Run] does. v is a pointer
// to a struct, and [App] builds the command tree from it. AppFrom adds
// [Defaults], so the program gets help, a version and completion. The options
// in opts come after.
//
// Pass [App] to [RunError] to choose the [context.Context], or to get the
// error.
func AppFrom[T *E, E any](v T, opts ...Option) {
	RunContext(DefaultContext, prepend(opts, App(v), Defaults())...)
}

// Context is the execution (run) context used by [Run]/[RunContext].
type Context struct {
	// Exit is the exit func.
	Exit func(int)
	// Panic is the panic func.
	Panic func(any)
	// Comp is the completion func.
	Comp func(*Context) error
	// Stdin is the standard in to use, normally [os.Stdin].
	Stdin io.Reader
	// Stdout is the standard out to use, normally [os.Stdout].
	Stdout io.Writer
	// Stderr is the standard error to use, normally [os.Stderr].
	Stderr io.Writer
	// Args are the arguments to parse, normally [os.Args][1:].
	Args []string
	// EmitExecExitError toggles emitting captured stderr output from
	// [exec.ExitError] to [Context.Stderr].
	EmitExecExitError bool
	// OnErr is the on error handling. Used by the default Handle func.
	OnErr OnErr
	// Continue is the func used to decide if it should continue on an error.
	Continue func(*Command, error) bool
	// Handler is the func used to handle errors within [Run]/[RunContext].
	Handler func(error) bool
	// Override override expansion keys.
	Override func(ConfigType, string) (any, bool, error)
	// Root is the root command created within [Run]/[RunContext].
	Root *Command
	// Exec is the exec target, determined by the Root's definition and after
	// Args.
	Exec *Command
	// Vars are the variables parsed from the flag definitions of the Root
	// command and its sub-commands.
	Vars Vars
	// Interpolate interpolates variables based on the context.
	Interpolate func(*Context, any) (any, error)
	// Lookup retrieves config variables based on the context.
	Lookup func(*Context, ConfigType, string) (any, error)
	// Loader is the config loader func.
	Loader func(*Context, ConfigType, string) (any, bool, error)

	// files are the config files that were read.
	files []configFile
	// loaded is true when the config files were read.
	loaded bool
	// filled are the names of the flags that the environment or a config
	// file filled.
	filled map[string]bool
	// plus is true while the parse sets a flag from its plus form.
	plus bool
	// noValue is true while the parse sets a flag with [OptionalAtEnd] that
	// is the last word without a value.
	noValue bool
	// sole is true while the parse reads a flag with [SoleArg] that is the
	// only word of the command line.
	sole bool
}

// NewContext creates a new run context.
func NewContext(opts ...Option) (*Context, error) {
	ctx := &Context{
		Exit: os.Exit,
		Panic: func(v any) {
			panic(v)
		},
		Comp:              DefaultComp,
		Stdin:             os.Stdin,
		Stdout:            os.Stdout,
		Stderr:            os.Stderr,
		Args:              DefaultStripTestFlags(os.Args[1:]),
		EmitExecExitError: DefaultEmitExecExitError,
		Interpolate:       DefaultInterpolate,
		Lookup:            DefaultLookup,
		Loader:            DefaultLoader,
	}
	ctx.Continue = DefaultContinueHandler(ctx)
	ctx.Handler = DefaultErrorHandler(ctx)
	if err := Apply(ctx, opts...); err != nil {
		return ctx, err
	}
	if ctx.Vars == nil {
		ctx.Vars = make(Vars)
	}
	if ctx.Root == nil {
		var err error
		if ctx.Root, err = NewCommand(opts...); err != nil {
			return ctx, err
		}
	}
	return ctx, nil
}

// Parse parses the context args, then fills each flag that the args did not
// set, with [Context.Fill].
func (ctx *Context) Parse() error {
	if ctx.Root.Comp && len(ctx.Args) != 0 && strings.HasPrefix(ctx.Args[0], DefaultCompName) {
		return ctx.Comp(ctx)
	}
	var err error
	if ctx.Exec, ctx.Args, err = Parse(ctx, ctx.Root, ctx.Args); err != nil {
		return err
	}
	if err := ctx.Fill(ctx.Exec); err != nil {
		return newCommandError(ctx.Exec.Name, err)
	}
	return nil
}

// Comps returns the completions for the context. The first arg is the name
// of the completion command, and the last arg is the word to complete.
//
// Comps ignores each error in the args before the last arg, as cobra does.
// After `--`, or after the first positional argument of a command with
// [Command.StopAtArg], it completes only positional arguments. It never
// offers a hidden or a deprecated flag, nor a hidden or a deprecated command.
func (ctx *Context) Comps() ([]Completion, CompDirective, error) {
	n := len(ctx.Args)
	if n < 2 {
		return nil, CompError, ErrInvalidArgCount
	}
	n--
	c := &Context{
		Root:   ctx.Root,
		Stdout: io.Discard,
		Stderr: io.Discard,
		Panic:  func(any) {},
		Exit:   func(int) {},
		Continue: func(*Command, error) bool {
			return true
		},
		Args: ctx.Args[1:n],
		Vars: make(Vars),
	}
	var end bool
	c.Exec, c.Args, end, _ = parse(c, c.Root, c.Args)
	// a value from the environment or a config file is a help, and its
	// error is not
	_ = c.Fill(c.Exec)
	var comps []Completion
	var dir CompDirective
	var err error
	switch toComplete := ctx.Args[n]; {
	case end:
		comps, dir, err = c.compArgs(toComplete, false)
	case strings.HasPrefix(toComplete, "+") && strings.Contains(toComplete, "=") && c.Exec.plusFlag(toComplete[1:]) != nil:
		// +f=value
		name, value, _ := strings.Cut(toComplete, "=")
		r := []rune(name)
		g := c.Exec.Flag(string(r[len(r)-1:]), true, true)
		if g == nil || !g.AllowPlus {
			return nil, CompDefault, nil
		}
		comps, dir, err = c.compFlagValue(g, value)
	case strings.HasPrefix(toComplete, "+") && c.Exec.hasPlus():
		// the plus forms of the short flags, such as +e and +o
		comps, dir = c.Exec.CompPlus(toComplete[1:], false, false)
	case strings.HasPrefix(toComplete, "-") && strings.Contains(toComplete, "="):
		// --flag=value and -f=value
		name, value, _ := strings.Cut(toComplete, "=")
		var g *Flag
		if long, ok := strings.CutPrefix(name, "--"); ok {
			// the negated form of a flag takes no value
			if v, neg, _ := c.Exec.longFlag(long); !neg {
				g = v
			}
		} else {
			r := []rune(name)
			g = c.Exec.Flag(string(r[len(r)-1:]), true, true)
		}
		if g == nil {
			return nil, CompDefault, nil
		}
		comps, dir, err = c.compFlagValue(g, value)
	case strings.HasPrefix(toComplete, "-"):
		comps, dir = c.Exec.CompFlags(strings.TrimLeft(toComplete, "-"), false, false, !strings.HasPrefix(toComplete, "--"))
	default:
		if g := compPrevFlag(c.Exec, prev(ctx.Args[1:], n-1)); g != nil {
			comps, dir, err = c.compFlagValue(g, toComplete)
		} else {
			comps, dir, err = c.compArgs(toComplete, true)
		}
	}
	if err != nil {
		return nil, CompError, err
	}
	return comps, dir &^ CompNoFilter, nil
}

// Validate validates the args with [Command.Validate], then sets the value
// of each positional argument of [Context.Exec] in [Context.Vars], then
// validates the flags of the command and of its parents. A flag with
// [Required] must have a value, and the flags of each [FlagGroup] must keep
// its rule. A value counts when it comes from the command line, the
// environment or a config file. A default does not count.
//
// The flags are not checked when the command has no exec func, because then
// [Context.Run] writes the help, or when it has a special value, such as the
// help, version and completion commands that [Defaults] adds. A `--help` or a
// `--version` flag stops the parse before Validate.
func (ctx *Context) Validate() error {
	// a sub command that waited for its first read failed to build
	if err := ctx.Exec.lazyErr(); err != nil {
		return err
	}
	if err := ctx.Exec.Validate(ctx.Args); err != nil {
		return err
	}
	if err := ctx.setArgs(ctx.Exec, ctx.Args); err != nil {
		return newCommandError(ctx.Exec.Name, err)
	}
	if ctx.Exec.Exec == nil || ctx.Exec.Special != "" {
		return nil
	}
	if err := ctx.validateFlags(); err != nil {
		return newCommandError(ctx.Exec.Name, err)
	}
	return nil
}

// Run runs the command. It runs the [Command.Before] funcs, the exec func,
// then the [Command.After] funcs. See [Before] and [After].
func (ctx *Context) Run(parent context.Context) error {
	switch {
	case ctx.Exec.Exec != nil:
		return ctx.exec(WithContext(parent, ctx))
	case DefaultSuggestionsEnabled && ctx.Exec.hasSubs() && len(ctx.Args) != 0:
		if err := ctx.Exec.Suggest(ctx.Args...); err != nil {
			return err
		}
	}
	_, _ = ctx.Exec.HelpContext(ctx).WriteTo(ctx.Stdout)
	return nil
}

// Populate populates the context's vars with the command's flag's default
// values when not already set. When all is true, all flag values will be
// populated with the default or zero value. When overwrite is true, any
// existing flag vars will be overwritten.
func (ctx *Context) Populate(cmd *Command, all, overwrite bool) error {
	if cmd.Flags == nil {
		return nil
	}
	for _, g := range cmd.Flags.Flags {
		if _, ok := ctx.Vars[g.Name]; ok && overwrite {
			delete(ctx.Vars, g.Name)
		}
		var value string
		switch {
		case g.Type == HookT, g.Def == nil && !all:
			continue
		case g.Def != nil:
			v, err := ctx.Expand(g.Def)
			if err != nil {
				return fmt.Errorf("populate %s: cannot expand %v (%T): %w", g.Name, g.Def, g.Def, err)
			}
			if value, err = asString[string](v); err != nil {
				return fmt.Errorf("populate %s: cannot expand %v (%T): %w", g.Name, g.Def, g.Def, err)
			}
		}
		if err := ctx.Vars.Set(ctx, g, value, false); err != nil {
			return fmt.Errorf("populate %s: %w", g.Name, err)
		}
	}
	return nil
}

// Expand expands a variable using [Context.Interpolate]. A nil context
// returns the variable as it is.
func (ctx *Context) Expand(v any) (any, error) {
	if ctx != nil && ctx.Interpolate != nil {
		return ctx.Interpolate(ctx, v)
	}
	return v, nil
}

// IsPlus returns true while a hook runs for the plus form of its flag, such
// as `+o name`, and false for the `-` form. See [AllowPlus].
func (ctx *Context) IsPlus() bool {
	return ctx.plus
}

// NoValue returns true while a hook runs for a flag with [OptionalAtEnd]
// that is the last word of the command line without a value, such as a lone
// `-o`.
func (ctx *Context) NoValue() bool {
	return ctx.noValue
}

// setArgs sets the value of each positional argument of cmd in the vars,
// from args, or from its default when args do not hold it. It converts and
// checks each value from args as the parse does for a flag. A variadic
// argument takes each arg that is left, and checks each path.
func (ctx *Context) setArgs(cmd *Command, args []string) error {
	for i, a := range cmd.Positional {
		g := a.Flag
		var values []string
		switch {
		case len(args) <= i:
		case a.Variadic():
			values = args[i:]
		default:
			values = args[i : i+1]
		}
		if len(values) == 0 {
			if g.Def == nil {
				continue
			}
			def, err := ctx.Expand(g.Def)
			if err != nil {
				return fmt.Errorf("arg %s: %w", g.Name, err)
			}
			if err := ctx.Vars.fill(ctx, g, def); err != nil {
				return fmt.Errorf("arg %s: %w", g.Name, err)
			}
			continue
		}
		delete(ctx.Vars, g.Name)
		for _, s := range values {
			if a.Variadic() && isPath(g.Elem) {
				// a variadic path checks each value, as a path flag does
				elem := *g
				elem.Type = g.Elem
				var err error
				if s, err = elem.pathValue(s, true); err != nil {
					return fmt.Errorf("arg %s: %w", g.Name, err)
				}
			}
			if err := ctx.Vars.set(ctx, g, s, true, false); err != nil {
				return fmt.Errorf("arg %s: %w", g.Name, err)
			}
		}
	}
	return nil
}

// exec runs the before funcs from the root down, the exec func of
// [Context.Exec], then the after funcs from the exec command up. A built-in
// command, such as help, runs only its exec func.
func (ctx *Context) exec(c context.Context) error {
	cmd := ctx.Exec
	if isBuiltin(cmd) {
		return cmd.Exec(c, ctx.Args)
	}
	var tree []*Command
	for x := cmd; x != nil; x = x.Parent {
		tree = append(tree, x)
	}
	for _, x := range slices.Backward(tree) {
		if x.Before == nil {
			continue
		}
		if err := x.Before(c, ctx.Args); err != nil {
			return err
		}
	}
	errs := []error{cmd.Exec(c, ctx.Args)}
	for _, x := range tree {
		if x.After != nil {
			errs = append(errs, x.After(c, ctx.Args))
		}
	}
	return joinErrors(errs...)
}

// isBuiltin returns true when cmd is the help, the version, the completion
// or the hidden `__docs` command, or a command below one.
func isBuiltin(cmd *Command) bool {
	for c := cmd; c != nil; c = c.Parent {
		switch {
		case c.Special == "help", c.Special == "version", c.Special == "comp", strings.HasPrefix(c.Special, "comp:"),
			c.Special == docsSpecial, strings.HasPrefix(c.Special, docsSpecial+":"):
			return true
		}
	}
	return false
}

// joinErrors returns the errors that are not nil. It returns one error as it
// is, so that a caller can still assert its type, and joins more than one with
// [errors.Join].
func joinErrors(errs ...error) error {
	errs = slices.DeleteFunc(errs, func(err error) bool {
		return err == nil
	})
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	}
	return errors.Join(errs...)
}

// compArgs returns the completions of a positional argument. When commands is
// true, it adds the sub commands of the command.
func (ctx *Context) compArgs(toComplete string, commands bool) ([]Completion, CompDirective, error) {
	cmd := ctx.Exec
	var comps []Completion
	if commands && len(ctx.Args) == 0 {
		comps, _ = cmd.CompCommands(toComplete, false, false)
	}
	// a positional argument completes by its type, and a type that completes
	// nothing falls back to the command
	a := cmd.argAt(len(ctx.Args))
	switch {
	case a != nil && a.Flag.CompFunc != nil:
		v, dir, err := compFunc(ctx, a.Flag.CompFunc, toComplete)
		return compNearest(append(comps, v...)), dir, err
	case a != nil && len(a.Flag.Allowed) != 0:
		values := make([]string, len(a.Flag.Allowed))
		for i, v := range a.Flag.Allowed {
			values[i] = fmt.Sprint(v)
		}
		if comps = compNearest(append(comps, compValues(cmd, toComplete, values)...)); len(comps) != 0 {
			return comps, CompNoFileComp | CompKeepOrder, nil
		}
		return nil, CompNoFileComp, nil
	case a != nil && isPath(a.elem()):
		elem := *a.Flag
		elem.Type = a.elem()
		v, dir := elem.compPath()
		return append(comps, v...), dir, nil
	case a == nil && len(cmd.Positional) != 0:
		// past the last argument
		if len(comps) != 0 {
			return comps, CompNoFileComp | CompKeepOrder, nil
		}
		return nil, CompNoFileComp, nil
	}
	switch {
	case cmd.CompFunc != nil:
		v, dir, err := compFunc(ctx, cmd.CompFunc, toComplete)
		return compNearest(append(comps, v...)), dir, err
	case len(cmd.ValidArgs) != 0:
		if cmd.maxArgs < 0 || len(ctx.Args) < cmd.maxArgs {
			comps = compNearest(append(comps, compValues(cmd, toComplete, cmd.ValidArgs)...))
		}
		if len(comps) != 0 {
			return comps, CompNoFileComp | CompKeepOrder, nil
		}
		return nil, CompNoFileComp, nil
	case len(comps) != 0:
		return comps, CompNoFileComp | CompKeepOrder, nil
	}
	return nil, CompDefault, nil
}

// compFlagValue returns the completions of the value of the flag.
func (ctx *Context) compFlagValue(g *Flag, toComplete string) ([]Completion, CompDirective, error) {
	switch {
	case g.CompFunc != nil:
		return compFunc(ctx, g.CompFunc, toComplete)
	case len(g.Allowed) == 0 && len(g.HelpValues) == 0 && isPath(g.Type):
		comps, dir := g.compPath()
		return comps, dir, nil
	case len(g.Allowed) == 0 && len(g.HelpValues) == 0:
		return nil, CompDefault, nil
	}
	// a slice completes the value after the last separator
	var head string
	if (g.Type == SliceT || g.Type == ArrayT) && g.Split != "" {
		if i := strings.LastIndex(toComplete, g.Split); i != -1 {
			head, toComplete = toComplete[:i+len(g.Split)], toComplete[i+len(g.Split):]
		}
	}
	// the allowed values, then the values of HelpValue, each with its usage.
	// An empty value, such as "" for a bare --help, has nothing to complete
	values := make([]string, 0, len(g.Allowed)+len(g.HelpValues))
	for _, v := range g.Allowed {
		if s := fmt.Sprint(v); s != "" {
			values = append(values, s)
		}
	}
	usages := make(map[string]string, len(g.HelpValues))
	for _, v := range g.HelpValues {
		if !slices.Contains(values, v.Name) {
			values = append(values, v.Name)
		}
		usages[v.Name] = v.Usage
	}
	comps := compValues(ctx.Exec, toComplete, values)
	if len(comps) == 0 {
		return nil, CompNoFileComp, nil
	}
	for i := range comps {
		comps[i].Name, comps[i].Usage = head+comps[i].Name, usages[comps[i].Name]
	}
	return comps, CompNoFileComp | CompKeepOrder, nil
}

// compFunc calls f, and keeps only the completions that start with
// toComplete, unless f returns [CompNoFilter].
func compFunc(ctx *Context, f func(*Context, string) ([]Completion, CompDirective, error), toComplete string) ([]Completion, CompDirective, error) {
	comps, dir, err := f(ctx, toComplete)
	if err != nil {
		return nil, CompError, err
	}
	if dir&CompNoFilter == 0 {
		comps = slices.DeleteFunc(comps, func(c Completion) bool {
			return !strings.HasPrefix(c.Name, toComplete) && !isActiveHelp(c)
		})
	}
	for i := range comps {
		comps[i].Dist = 0
	}
	return comps, dir, nil
}

// compValues returns each value that starts with toComplete. When none
// does, it returns each value within the maximum distance of the command, as
// a correction.
func compValues(cmd *Command, toComplete string, values []string) []Completion {
	var comps []Completion
	for _, s := range values {
		if strings.HasPrefix(s, toComplete) {
			comps = append(comps, NewCompletion(s, "", 0))
		}
	}
	if maxDist := maxDist(cmd); len(comps) == 0 && 0 < maxDist && toComplete != "" {
		r := []rune(foldCase(toComplete))
		for _, s := range values {
			if dist := Ldist([]rune(foldCase(s)), r); dist <= maxDist {
				comps = append(comps, NewCompletion(s, "", dist))
			}
		}
	}
	return compNearest(comps)
}

// compNearest keeps only the completions with the smallest distance, so
// that a correction shows only when nothing matches. It keeps the order.
func compNearest(comps []Completion) []Completion {
	if len(comps) == 0 {
		return nil
	}
	d := slices.MinFunc(comps, func(a, b Completion) int {
		return a.Dist - b.Dist
	}).Dist
	return slices.DeleteFunc(comps, func(c Completion) bool {
		return d < c.Dist
	})
}

// compPrevFlag returns the flag whose value follows s, such as `--config` or
// `-vc`. It returns nil when s is not a flag that takes a value, or when s
// holds the value, as in `--config=file` or `-cfile`.
func compPrevFlag(cmd *Command, s string) *Flag {
	switch {
	case len(s) < 2, s[0] != '-' && s[0] != '+', s == "--", strings.Contains(s, "="):
		return nil
	case s[0] == '+' && cmd.plusFlag(s[1:]) == nil:
		// a word such as +%Y is an argument
		return nil
	case strings.HasPrefix(s, "--"):
		if g, neg, _ := cmd.longFlag(s[2:]); g != nil && !neg && !g.NoArg {
			return g
		}
		return nil
	}
	r := []rune(s[1:])
	letters := cmd.letterClusters()
	for i, c := range r {
		switch g := cmd.Flag(string(c), true, true); {
		case g == nil, s[0] == '+' && !g.AllowPlus:
			return nil
		case g.NoArg:
		case letters, i == len(r)-1:
			// with bash's letters, the first letter that takes a value
			// takes the next word (D53)
			return g
		default:
			return nil
		}
	}
	return nil
}

// contextKey is the context key type.
type contextKey int

// context keys.
const (
	ctxKey contextKey = iota
)

// WithContext adds a [Context] to the parent [context.Context].
func WithContext(parent context.Context, ctx *Context) context.Context {
	return context.WithValue(parent, ctxKey, ctx)
}

// Ctx returns the context from the [context.Context].
func Ctx(ctx context.Context) (*Context, bool) {
	c, ok := ctx.Value(ctxKey).(*Context)
	return c, ok
}

// OnErr is the on error handling type.
type OnErr uint8

// On error handling types.
const (
	OnErrExit OnErr = iota
	OnErrContinue
	OnErrPanic
)

// Option returns the option that sets the error handling of the [Context]
// and of the [Command], such as `ox.Run(ox.OnErrPanic, ...)`.
func (e OnErr) Option() option {
	return option{
		name: "OnErr(" + e.String() + ")",
		ctx: func(ctx *Context) error {
			ctx.OnErr = e
			return nil
		},
		cmd: func(cmd *Command) error {
			cmd.OnErr = e
			return nil
		},
	}
}

// Error is a package error.
type Error string

// Error satisfies the [error] interface.
func (err Error) Error() string {
	return string(err)
}

// Errors.
const (
	// ErrUsageNotSet is the usage not set error.
	ErrUsageNotSet Error = "usage not set"
	// ErrCanOnlyBeUsedWithRootCommand is the can only be used with root command error.
	ErrCanOnlyBeUsedWithRootCommand Error = "can only be used with root command"
	// ErrAppliedToInvalidType is the applied to invalid type error.
	ErrAppliedToInvalidType Error = "applied to invalid type"
	// ErrInvalidArgCount is the invalid arg count error.
	ErrInvalidArgCount Error = "invalid arg count"
	// ErrInvalidFlagName is the invalid flag name error.
	ErrInvalidFlagName Error = "invalid flag name"
	// ErrInvalidShortName is the invalid short name error.
	ErrInvalidShortName Error = "invalid short name"
	// ErrCouldNotCreateValue is the could not create value error.
	ErrCouldNotCreateValue Error = "could not create value"
	// ErrUnknownCommand is the unknown command error.
	ErrUnknownCommand Error = "unknown command"
	// ErrUnknownFlag is the unknown flag error.
	ErrUnknownFlag Error = "unknown flag"
	// ErrAmbiguousFlag is the ambiguous flag error, for a prefix of a long
	// flag that matches more than one flag. See [Abbrev].
	ErrAmbiguousFlag Error = "ambiguous flag"
	// ErrUnknownLoader is the unknown loader error.
	ErrUnknownLoader Error = "unknown loader"
	// ErrUnknownKey is the unknown key error.
	ErrUnknownKey Error = "unknown key"
	// ErrMissingArgument is the missing argument error.
	ErrMissingArgument Error = "missing argument"
	// ErrUnexpectedArgument is the error of a long flag that takes no value
	// and gets one after `=`, as with `--verbose=1`. See [Getopt].
	ErrUnexpectedArgument Error = "unexpected argument"
	// ErrInvalidType is the invalid type error.
	ErrInvalidType Error = "invalid type"
	// ErrInvalidSize is the invalid size error.
	ErrInvalidSize Error = "invalid size"
	// ErrInvalidRate is the invalid rate error.
	ErrInvalidRate Error = "invalid rate"
	// ErrInvalidPortRange is the invalid port range error of
	// [ParsePortRange].
	ErrInvalidPortRange Error = "invalid port range"
	// ErrInvalidLayout is the invalid layout error of [Strftime].
	ErrInvalidLayout Error = "invalid layout"
	// ErrUnknownSize is the unknown size error.
	ErrUnknownSize Error = "unknown size"
	// ErrUnknownTagOption is the unknown tag option error.
	ErrUnknownTagOption Error = "unknown tag option"
	// ErrInvalidValue is the invalid value error.
	ErrInvalidValue Error = "invalid value"
	// ErrInvalidArg is the invalid arg error.
	ErrInvalidArg Error = "invalid arg"
	// ErrInvalidConversion is the invalid conversion error.
	ErrInvalidConversion Error = "invalid conversion"
	// ErrInvalidOp is the invalid op error.
	ErrInvalidOp Error = "invalid op"
	// ErrInvalidKey is the invalid key error.
	ErrInvalidKey Error = "invalid key"
	// ErrInvalidFilter is the invalid filter error.
	ErrInvalidFilter Error = "invalid filter"
	// ErrTypeMismatch is the type mismatch error.
	ErrTypeMismatch Error = "type mismatch"
	// ErrNotImplemented is the not implemented error.
	ErrNotImplemented Error = "not implemented"
	// ErrInvalidConfig is the invalid config error, for a config file that
	// its format cannot decode.
	ErrInvalidConfig Error = "invalid config"
	// ErrConfigNotFound is the config not found error.
	ErrConfigNotFound Error = "config not found"
	// ErrExit is the exit error.
	ErrExit Error = "exit"
	// ErrDuplicateFlag is the duplicate flag error, for two flags of a
	// command with the same name.
	ErrDuplicateFlag Error = "duplicate flag"
	// ErrNotExist is the does not exist error of a [FileT] or a [DirT].
	ErrNotExist Error = "does not exist"
	// ErrExist is the exists error of a path with [NotExist].
	ErrExist Error = "exists"
	// ErrIsDir is the is a directory error of a [FileT].
	ErrIsDir Error = "is a directory"
	// ErrNotDir is the not a directory error of a [DirT].
	ErrNotDir Error = "not a directory"
	// ErrRequiredFlag is the required flag error of a flag with [Required]
	// that has no value.
	ErrRequiredFlag Error = "required flag"
	// ErrOnlyOneOf is the error of the flags of [OnlyOneOf] when two or more
	// of them have a value.
	ErrOnlyOneOf Error = "only one of the flags can be set"
	// ErrAllOrNoneOf is the error of the flags of [AllOrNoneOf] when some of
	// them have a value, and others do not.
	ErrAllOrNoneOf Error = "all or none of the flags must be set"
	// ErrAtLeastOneOf is the error of the flags of [AtLeastOneOf] when none of
	// them has a value.
	ErrAtLeastOneOf Error = "at least one of the flags must be set"
)

// SuggestionError is a suggestion error.
type SuggestionError struct {
	Parent  *Command
	Arg     string
	Command *Command
}

// NewSuggestionError creates a suggestion error.
func NewSuggestionError(parent *Command, arg string, command *Command) error {
	return &SuggestionError{
		Parent:  parent,
		Arg:     arg,
		Command: command,
	}
}

// Error satisfies the [error] interface.
func (err *SuggestionError) Error() string {
	return fmt.Sprintf(text.SuggestionErrorMessage, ErrUnknownCommand, err.Arg, err.Parent.Name)
}

// Unwrap satisfies the [errors.Unwrap] interface.
func (err *SuggestionError) Unwrap() error {
	return ErrUnknownCommand
}

// ErrorDetails returns error details. Used by [DefaultErrorHandler].
func (err *SuggestionError) ErrorDetails() string {
	return fmt.Sprintf(text.SuggestionErrorDetails, err.Command.Name)
}

// FlagError is an error of a flag on the command line. The parse returns it,
// and passes it to [Context.Continue]. A program reads its fields with
// [errors.As], so that it can write its own message, such as the messages of
// GNU getopt. An error from the environment, a config file or a positional
// argument is not a FlagError.
type FlagError struct {
	// Kind is the kind of the fault: [ErrUnknownFlag], [ErrMissingArgument],
	// [ErrAmbiguousFlag], [ErrInvalidValue] or [ErrUnexpectedArgument]. It is
	// [ErrInvalidValue] for any other error of a value, such as an error of
	// a hook func. It is empty for [ErrExit], which a value of
	// [HelpValue] gives.
	Kind Error
	// Arg is the flag as the command line wrote it, such as -z, +o, --foo or
	// --co, without a value.
	Arg string
	// Word is the word of the command line that holds the flag, such as
	// --foo=x or -lz.
	Word string
	// Flag is the flag, or nil for an unknown or an ambiguous flag.
	Flag *Flag
	// Value is the value that the command line gave, for [ErrInvalidValue]
	// and [ErrUnexpectedArgument].
	Value string
	// Matches are the long names that an ambiguous prefix matches, such as
	// --color and --context, in the order in which the command defines its
	// flags, then those of each parent.
	Matches []string
	// Suggested is the long name that is nearest to an unknown long flag,
	// such as --name for --naem. It is empty when no name is near, or when
	// [DefaultSuggestionsEnabled] is false. See [MaxDist].
	Suggested string
	// Err is the error under the flag, as the text of the error writes it.
	// It wraps Kind, and it can wrap a cause, such as an error of strconv.
	Err error
}

// newFlagError creates a flag error. word is the word of the command line,
// and arg is the flag in it, such as --d or -d. g is the flag, or nil.
func newFlagError(word, arg string, g *Flag, value string, err error) *FlagError {
	fe := &FlagError{Arg: arg, Word: word, Flag: g, Value: value, Err: err}
	for _, kind := range []Error{ErrUnexpectedArgument, ErrAmbiguousFlag, ErrMissingArgument, ErrUnknownFlag, ErrInvalidValue} {
		if errors.Is(err, kind) {
			fe.Kind = kind
			break
		}
	}
	if fe.Kind == "" && !errors.Is(err, ErrExit) {
		fe.Kind = ErrInvalidValue
	}
	switch fe.Kind {
	case ErrInvalidValue, ErrUnexpectedArgument:
	default:
		fe.Value = ""
	}
	return fe
}

// Error satisfies the [error] interface.
func (err *FlagError) Error() string {
	return err.Arg + ": " + err.Err.Error()
}

// ErrorDetails returns the suggestion for an unknown long flag, or an empty
// string. Used by [DefaultErrorHandler].
func (err *FlagError) ErrorDetails() string {
	if err.Suggested == "" {
		return ""
	}
	return fmt.Sprintf(text.SuggestionErrorDetails, err.Suggested)
}

// Getopt returns the message of GNU getopt for the error, without the name of
// the program, such as `invalid option -- 'z'` or `option '--co' is
// ambiguous; possibilities: '--color' '--context'`. The texts are the
// variables of package text that start with Getopt. A message names a short
// flag by its letter, an unknown or an ambiguous long flag by the word as the
// command line wrote it, and any other long flag by its name. It returns
// false for a kind that has no message of getopt, such as [ErrInvalidValue],
// because each GNU program writes its own message for a bad value.
func (err *FlagError) Getopt() (string, bool) {
	long := strings.HasPrefix(err.Arg, "--")
	switch {
	case err.Kind == ErrUnknownFlag && long:
		return fmt.Sprintf(text.GetoptUnknownLong, err.Word), true
	case err.Kind == ErrUnknownFlag:
		return fmt.Sprintf(text.GetoptUnknownShort, err.Arg[1:]), true
	case err.Kind == ErrMissingArgument && long && err.Flag != nil:
		return fmt.Sprintf(text.GetoptMissingLong, "--"+err.Flag.Name), true
	case err.Kind == ErrMissingArgument:
		return fmt.Sprintf(text.GetoptMissingShort, err.Arg[1:]), true
	case err.Kind == ErrUnexpectedArgument && err.Flag != nil:
		return fmt.Sprintf(text.GetoptUnexpected, "--"+err.Flag.Name), true
	case err.Kind == ErrAmbiguousFlag:
		var sb strings.Builder
		_, _ = fmt.Fprintf(&sb, text.GetoptAmbiguous, err.Word)
		for _, s := range err.Matches {
			_, _ = fmt.Fprintf(&sb, text.GetoptPossibility, s)
		}
		return sb.String(), true
	}
	return "", false
}

// Unwrap returns the kind and the error under the flag, so that
// [errors.Is] finds the kind, and [errors.As] finds the cause.
func (err *FlagError) Unwrap() []error {
	if err.Kind == "" {
		return []error{err.Err}
	}
	return []error{err.Kind, err.Err}
}

// Wrap wraps a line of text to the specified width, adding a prefix of empty
// prefixWidth to each wrapped line. The text of each line starts after
// prefixWidth columns, so each line ends inside width, unless a word is
// wider than width less prefixWidth.
func Wrap(s string, width, prefixWidth int) string {
	words := strings.Fields(strings.TrimSpace(s))
	if len(words) == 0 {
		return ""
	}
	prefix := strings.Repeat(" ", prefixWidth)
	var sb strings.Builder
	_, _ = sb.WriteString(words[0])
	left := width - prefixWidth - DefaultWidth(words[0])
	for _, word := range words[1:] {
		if left < DefaultWidth(word)+1 {
			_, _ = sb.WriteString("\n")
			_, _ = sb.WriteString(prefix)
			left = width - prefixWidth - DefaultWidth(word)
		} else {
			_, _ = sb.WriteString(" ")
			left -= 1 + DefaultWidth(word)
		}
		_, _ = sb.WriteString(word)
	}
	return sb.String()
}

// Ldist is a Levenshtein distance implementation.
func Ldist[T []E, E cmp.Ordered](a, b T) int {
	m, n := len(a), len(b)
	v := make([]int, m+1)
	var i, j, d, l int
	for i = range m + 1 {
		v[i] = i
	}
	for i = range n {
		for v[0], j, d = i+1, 1, i; j <= m; j, d = j+1, l {
			if l = v[j]; a[j-1] != b[i] {
				d++
			}
			v[j] = min(v[j-1]+1, v[j]+1, d)
		}
	}
	return v[m]
}

// readBuildInfo reads the build info. A test replaces it.
var readBuildInfo = debug.ReadBuildInfo

// BuildVersion returns the version of the main module from the build info,
// or "(devel)".
func BuildVersion() string {
	ver := "(devel)"
	if info, ok := readBuildInfo(); ok {
		mod := &info.Main
		if mod.Replace != nil {
			mod = mod.Replace
		}
		if mod.Version != "" && mod.Version != "(devel)" {
			ver = mod.Version
		}
	}
	return ver
}

// versionOf returns ver, or the version of the build info when ver is empty or
// [DefaultVersionPlaceholder]. When the build info has no version, as in a
// build with `go run`, it returns ver.
func versionOf(ver string) string {
	if ver != "" && ver != DefaultVersionPlaceholder {
		return ver
	}
	if v := BuildVersion(); v != "(devel)" {
		return v
	}
	return ver
}

// prepend is a generic prepend.
func prepend[S ~[]E, E any](v S, s ...E) S {
	return append(s, v...)
}

// compActiveHelpVar returns the name of the environment variable that turns
// off ActiveHelp for the program.
func compActiveHelpVar(name string) string {
	return strings.ToUpper(regexp.MustCompile(`[^A-Za-z0-9_]`).ReplaceAllString(name, "_")) + DefaultCompActiveHelpSuffix
}

// isActiveHelp returns true when c is a line of ActiveHelp.
func isActiveHelp(c Completion) bool {
	return strings.HasPrefix(c.Name, DefaultCompActiveHelpMarker)
}

// asExitError is a standin for Go 1.26's errors.AsType.
//
// TODO: remove when tinygo supports go1.26.
func asExitError(err error) (*exec.ExitError, bool) {
	if e := (*exec.ExitError)(nil); errors.As(err, &e) {
		return e, true
	}
	return nil, false
}
