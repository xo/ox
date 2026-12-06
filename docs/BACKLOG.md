# Backlog

The work in `ox` that is known and not done, ordered by importance. A
decision about any item goes in [PLAN.md](PLAN.md), and the design of the
planned work is in [DESIGN.md](DESIGN.md). When an item is done, remove it
here and name it in the commit message.

The number of an item never changes, so the order of the numbers is not the
order of importance. B1 to B21 were collected on 2026-09-27, B22 to B29 on
2026-11-09, B30 to B51 on 2026-11-26, B52 on 2026-11-27, B53 to B60 on
2026-11-28, B61 on 2026-12-05, and B62 to B68 on 2026-12-06. A line number
is at `c7da45b` for B13 and B61, at `1390b66` for B66 to B68, at `eae81b9`
for the other items up to B21, and at `bb2641a` after that. Each item names
where it came from:

1. Probe: a small program ran `ox` and showed the fault.
2. Read: the fault comes from reading the code, and no program ran it.
3. TODO: a `TODO` comment in the code.
4. Lint: a finding of `go vet` or `golangci-lint`.
5. README, or `notes.txt`: the text names something that the code does not
   do. `notes.txt` is a maintainer's file in the repository folder. Git
   ignores it, because `.gitignore` ignores `*.txt`.
6. A session: another session asked for it, such as the `usql` session.

Issues and pull requests are off on GitHub (D25), so no item comes from
there.

Eleven items closed on 2026-11-26. The split into modules of D33 and the
config loading of D34 closed B5, B6, B8, B23, B44 and B45. Every module
passes `go vet`, which closed B15. B29 closed, because a maintainer asked
that config loading work properly (D34). B31 replaces B9. B23 holds what B24
asked, because `usql` uses its only annotation to keep an option out of the
environment. B27 closed, because the `usql` session confirmed that a flag of
type `HookT` and `NoArg` cover its custom value types.

On 2026-11-27 one agent took the open items in order, and closed B32, B28,
B35, B36, B14, B42, B16, B1, B2, B7, B3, B4, B10, B11, B12, B17, B18, B21,
B43, B46, B47, B48, B49, B50 and B51. D36 lists the choices that it made.
A maintainer tagged `v0.1.0` the same day, which closed B22. B13 waits
for the `go` line of D24. B55 closed on 2026-11-28 (D44), and B19, B52, B53
and B54 closed the same day (D45, D46, D47 and D48), then B56, B57 and B58
(D53), and B59 and B60 (D54). B62 to B65 closed on 2026-12-06 (D58).

## Priority 1: needed before usql moves, or wrong today

The `usql` session said on 2026-11-26 that a maintainer decided that `usql`
moves from `cobra` to `ox` now (D22). Later that day it said that a
maintainer decided two more things: `usql` drops its `USQL_<OPTION>`
variables, so it uses none of `EnvPrefix`, `NoEnv` and `EnvVar`, and `usql`
commits the move only against a tag of `ox`. What `usql` needs before that
tag is, in order: B33, B32, B25, and the tag (B22). Agents finished B33,
B32 for psql's layout, B25, B20, B31, B37, B38, B30, B34, B26, B39, B40 and B41
the same day, and the work was merged in the main checkout. The backlog agent
finished the rest of B32 on 2026-11-27 (D36). A maintainer tagged
`v0.1.0` the same day, so no item is left for `usql`. The `usql` session built a prototype with every option of `usql` on
`bb2641a` and the staged changes, and sent its list in this order. It writes
its side against a local checkout. Tell the session named `usql` when each
item lands, with its API names.

The prototype found that these work today, with no change to `ox`:

1. A `HookT` flag with a `func(string)` default appends in the order of the
   command line. A probe on 2026-11-09 gave `[set=A=1 pset=x=2 set=B=3]`
   for `-v A=1 -P x=2 --set B=3`, and `-F` can append two entries.
2. Combined short options, such as `-Aq` and `-zX`, and `-vA=1` and `-F=,`.
3. `NoArg(true, "")` switches, and `NoArg(true, true)` for an optional
   bool. `--no-init=maybe` fails.
4. Aliases, `--`, and `ValidArgs(0, 1)`, which refuses a second argument.
5. A hidden flag with `Short("h")` and a hook that fails, so that psql's
   `-h` stops at once.
6. Help sections, `Spec`, `Banner` and `Footer`.
7. Help and version flags that the program defines with
   `Special("hook:help")` or `Special("hook:version")`, its own short name,
   usage and section, together with the `Help()` and `Version()` options. A
   probe found that `-V` fails with "missing argument" without `Version()`.
8. A root command with no sub commands gets the hidden flags
   `--completion-script-bash`, `--completion-script-zsh`,
   `--completion-script-fish`, `--completion-script-powershell` and
   `--no-descriptions` from `Comp()`, and no `completion` sub command. So a
   positional argument named `completion` stays a DSN. These are the names
   that `usql` uses with `cobra`.
9. The usage as text, and a run that returns its error. Since 2026-11-27,
   `Command.UsageString` and `RunError` do each one in one call (D36).

## Priority 2: the planned direction

No item is open.

## Priority 3: config loading and smaller faults

The `hail` session asked on 2026-12-06 which behaviors of GNU
`getopt_long` `ox` supports, for its applets. Probes against `v0.8.0` found
seven gaps. B62 to B65 closed with D58. `hail` handles B66, B67 and B68 by
hand, as GNU programs do before they call `getopt`. The design of each one
is in "GNU getopt_long for the applets of hail" in [DESIGN.md](DESIGN.md),
and it is proposed.

### B66. ox does not read the old numeric options.

- Where: `parse` at `parse.go:45`.
- Plain description: GNU `head -5` means `head -n 5`, and `tail +3`,
  `tail -3c`, `nice -10`, `fold -80` and `uniq -2` are like it. `ox` fails
  on `-5` with `ErrUnknownFlag`, and reads `+3` as an operand. `hail`
  rewrites these words before it passes them to `ox.Args`, as GNU does
  before `getopt`. `NumberWords` lets the command do the rewrite.
- Found: Probe, and a session: `hail`, item 2. `hail` does it by hand.

### B67. ox cannot write the texts of GNU getopt.

- Where: `text/text.go`, which has no such text.
- Plain description: GNU programs write texts such as
  `invalid option -- 'z'` and `unrecognized option '--foo'`. `ox` writes
  `error: -z: unknown flag` with `Run`, and nothing with `RunError`.
  `FlagError.Getopt` writes the text of GNU from the fields of
  `FlagError`.
- Found: Probe, and a session: `hail`, item 4. `hail` does it by hand from
  the fields of `FlagError`.

### B68. A flag cannot be taken only as the sole argument.

- Where: `parse` at `parse.go:45`.
- Plain description: GNU `true` and `[` take `--help` and `--version` only
  when the flag is the only word of the command line. In any other place,
  `true` ignores the word, and `[` reads it as an operand. `ox` takes a flag
  in any place. `SoleArg()` takes a flag only as the only word.
- Found: Probe, and a session: `hail`, item 7. `hail` does it by hand.

### B13. Two stand-ins wait for the `go` line to move to Go 1.26.

- Where: `fields` at `cmd.go:2118-2131`, and `asExitError` at
  `ox.go:1183-1192`.
- Text: `// TODO: remove this after tinygo supports go1.26+` and
  `// TODO: remove when tinygo supports go1.26.`
- Plain description: Use `reflect.Type.Fields` and `errors.AsType` when
  every compiler that `ox` supports has them.
- Found: TODO. Lint: `modernize` reports the `NumField` loop in `fields`.
- Still open on 2026-12-05: TinyGo 0.44.0 and 0.45.0 both have
  `reflect.Type.Fields` and `errors.AsType`, so TinyGo does not block the
  change. But each `go.mod` declares `go 1.25` (D24), and Go 1.25 has
  neither. So the stand-ins stay until the `go` line moves to `go 1.26`,
  when Go 1.28 comes out. When the change lands, also change the two
  comments, because they name TinyGo and not the `go` line.

### B61. A map flag sorts its keys with its own func, because of TinyGo 0.45.0.

- Where: `sortedKeys` at `value.go:458-480`.
- Text: `// TODO: use slices.Sorted(maps.Keys(m)) again when TinyGo compiles it.`
- Plain description: TinyGo 0.45.0 fails with "verification error after
  compiling package" on `cmp.Less[uint32]`, which `slices.Sorted` reaches
  for the `uint32` keys of a map flag. `sortedKeys` compares the keys with
  `<` in its own func, so `ox` builds (D56). When every TinyGo release that
  CI tests compiles `slices.Sorted(maps.Keys(m))` for each key type of a map
  flag, use it again in `valMap.String` and `valMap.Keys`, and remove
  `sortedKeys`. A float key that is NaN then sorts first again.
- Found: TODO.
