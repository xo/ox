package ox

import (
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo/ox/strcase"
)

func TestInterpolateVar(t *testing.T) {
	root := &Command{
		Name: "MyApp",
	}
	home, user := os.Getenv("HOME"), os.Getenv("USER")
	pwd, err := DefaultGetwd()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	configDir, err := userConfigDir()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	cacheDir, err := userCacheDir()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	stateDir, err := UserStateDir()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	tests := []struct {
		v   string
		exp string
	}{
		{``, ``},
		{`a`, `a`},
		// a backslash is as written, unless a $ follows it (D55)
		{`\\`, `\\`},
		{`\{`, `\{`},
		{`\{\}`, `\{\}`},
		{` \{\} `, ` \{\} `},
		{`C:\Users\x`, `C:\Users\x`},
		{`\\server\share`, `\\server\share`},
		{`a\nb`, `a\nb`},
		{`\$A`, `$A`},
		{`\\$A`, `\` + longstr},
		{`\\\$A`, `\$A`},
		{`a\\\\$`, `a\\$`},
		{`C:\Users\\$A`, `C:\Users\` + longstr},
		{` {} `, ` {} `},
		{`A`, `A`},
		{`$`, `$`},
		{`$$`, `$$`},
		{`${}`, `${}`},
		{` $$ `, ` $$ `},
		{`foo`, `foo`},
		{`$ABC`, ``},
		{`$A`, longstr},
		{`$A{}`, longstr},
		{`${A}`, longstr},
		{`${A|upper}`, strings.ToUpper(longstr)},
		{` ${A} `, ` ` + longstr + ` `},
		{` {${A}} `, ` {` + longstr + `} `},
		{` {$A\}} `, ` {` + longstr + `\}} `},
		{` {${A|upper}} `, ` {` + strings.ToUpper(longstr) + `} `},
		{` [${A|upper}] `, ` [` + strings.ToUpper(longstr) + `] `},
		{` /${A|upper|lower}/ `, ` /` + longstr + `/ `},
		{` {${A\}} `, ` { `},  // bad substitution
		{` {${A\\}} `, ` { `}, // bad substitution
		{` {${\\}} `, ` { `},  // bad substitution
		{`${||foo}`, `foo`},
		{`${|upper}`, ``},
		{`$A{|upper}`, strings.ToUpper(longstr)},
		{`$PWD`, pwd},
		{`$HOME`, home},
		{`$USER`, user},
		{`$APPNAME`, root.Name},
		{`$CONFIG`, configDir},
		{`$APPCONFIG`, filepath.Join(configDir, root.Name)},
		{`$CACHE`, cacheDir},
		{`$STATE`, stateDir},
		{`$APPCACHE`, filepath.Join(cacheDir, root.Name)},
		{`$APPSTATE`, filepath.Join(stateDir, root.Name)},
		{`$NUMCPU`, strconv.Itoa(runtime.NumCPU())},
		{`$NUMCPU2`, strconv.Itoa(runtime.NumCPU() + 2)},
		{`$NUMCPU2X`, strconv.Itoa(runtime.NumCPU() * 2)},
		{`$ARCH`, runtime.GOARCH},
		{`$OS`, runtime.GOOS},
		{`$ENV{HOME}`, home},
		{`$ENV{NOT_DEFINED}`, ``},
		{`$ANY{HOME}`, home},
		{`${any::HOME}`, home},
		{`$ANY{MY_OVERRIDE}`, `override`},
		{`$MY_OVERRIDE`, `override`},
		{`$MY_OVERRIDE{foo}`, `bar`},
		{`$MY_OVERRIDE{foo|upper}`, `BAR`},
		{`${MY_OVERRIDE|upper}`, `OVERRIDE`},
		{`${MY_OVERRIDE::e||blah|upper}`, `BLAH`},
		{`$HOME/$USER/$APPNAME`, home + `/` + user + `/` + root.Name},
		{` $HOME $USER $APPNAME `, ` ` + home + ` ` + user + ` ` + root.Name + ` `},
		{`$HOME$USER$APPNAME`, home + user + root.Name},
		{`$HOME$USER${APPNAME}`, home + user + root.Name},
		{`$HOME${USER}${APPNAME}`, home + user + root.Name},
		{`$HOME${USER${APPNAME}`, home + "${USER" + root.Name},
		{`$HOME${USER$APPNAME`, home + "${USER" + root.Name},
		{`//$OS//`, `//` + runtime.GOOS + `//`},
		{`//${OS}//`, `//` + runtime.GOOS + `//`},
		{`${HOME|upper}${USER|upper}${APPNAME|upper}`, strings.ToUpper(home) + strings.ToUpper(user) + strings.ToUpper(root.Name)},
		{`// $HOME/.${APPNAME|lower}rc //`, `// ` + home + `/.` + strings.ToLower(root.Name) + `rc //`},
		{`${UNDEFINED||a}`, `a`},
		{`$ENV{HOME||a}`, home},
		{`${env::HOME||a}`, home},
		{`${__undef__||a}`, `a`},
		{`${__undef__||a|upper}`, `A`},
		{`${__undef__||a||b}`, `a`},
		{`${__undef__||a||b|upper}`, `A`},
		{`${env::__undef__||a}`, `a`},
		{`${env::__undef__||a|upper}`, `A`},
		{`${env::__undef__||a||b}`, `a`},
		{`${env::__undef__||a||b|upper}`, `A`},
		{`$$FOO`, `$`},
		{`$$HOME`, `$` + home},
		{`$$HOME_`, `$`},
		{`$$ENV{HOME}`, `$` + home},
		{`$$ENV{HOME}_`, `$` + home + `_`},
		{`$MO_999_`, `COW GOES MOO`},
		{`$MO_999__`, ``},
		{`${MO_999_}`, `COW GOES MOO`},
		{`${_MO_999_}`, ``},
		{`${_MO_999_`, `${_MO_999_`},
		{`${MO_999_|lower}`, `cow goes moo`},
		// filters
		{`${undef||a|sha1}`, `86f7e437faa5a7fce15d1ddcb9eaeaea377667b8`},
		{`${undef||a|sha1|md5}`, `77de54ccf56eb6f7dbf99e4d3be949ab`},
		{`${undef||a|sha1|md5|sha256}`, `03fe963498c652c72bf590b3baa2a327ac8976989a6f024994f923a221ffc931`},
		{`${undef||a|sha1|md5|sha512}`, `1e7ecf724efcf303623dde1b992b9dc107cb9e77cff0acd8d1bd238713be182282e84daa511a6c3b6f083662c5395bfa8793319dd0c6d8fef2999a532a64cb5e`},
		{`${||a|sha1}`, `86f7e437faa5a7fce15d1ddcb9eaeaea377667b8`},
		{`${||a|sha1|md5}`, `77de54ccf56eb6f7dbf99e4d3be949ab`},
		{`${||a|sha1|md5|sha256}`, `03fe963498c652c72bf590b3baa2a327ac8976989a6f024994f923a221ffc931`},
		{`${||a|sha1|md5|sha512}`, `1e7ecf724efcf303623dde1b992b9dc107cb9e77cff0acd8d1bd238713be182282e84daa511a6c3b6f083662c5395bfa8793319dd0c6d8fef2999a532a64cb5e`},
		{`${HOME|kebab}`, strcase.ToKebab(home)},
		{`${A|camel}`, strcase.ForceCamelIdentifier(longstr)},
		{`${A|snake}`, strcase.ToSnake(longstr)},
		{`${A|ident}`, strcase.ToIdentifier(longstr)},
		{`${A|kebab}`, strcase.ToKebab(longstr)},
		{`${||user_account|plural}`, `user_accounts`},
		{`${||UserAccount|plural}`, `UserAccounts`},
		{`${||people|singular}`, `person`},
		{`${||UserIDs|singular}`, `UserID`},
		{`${||Category|plural|snake}`, `categories`},
		{`${||user_accounts|singular|camel}`, `UserAccount`},
		// bash-like
		{`${HOME:-foo}`, home},
		{`${ABC:-foo}`, `foo`},
		{`${ABC:-||bar}`, `bar`},
		{`${HOME:1}`, home[1:]},
		{`${HOME: 1 }`, home[1:]},
		{`${HOME: 1 : 2 }`, home[1:3]},
		{`${HOME:-1}`, home}, // :- matches the default operator
		{`${HOME: -1}`, home[len(home)-1:]},
		{`${HOME: -2}`, home[len(home)-2:]},
		{`${HOME:1:-2}`, home[1 : len(home)-2]},
		{`${HOME:1:-2|upper}`, strings.ToUpper(home[1 : len(home)-2])},
		{`${HOME|base}`, filepath.Base(home)},
		{`${HOME| base }`, filepath.Base(home)},
		{`${HOME|dir}`, filepath.Dir(home)},
		{`${HOME| dir }`, filepath.Dir(home)},
		{`${VERSION#v}`, `0.1.0`},
		{`${HOME#/home}`, strings.TrimPrefix(home, "/home")},
		{`${HOME%/` + user + `}`, strings.TrimSuffix(home, "/"+user)},
		{`${A/a/|trim}`, `really long long string`},
		{`${X#aX}`, `bXc`},
		{`${X#*X}`, `bXc`},
		{`${X##*X}`, `c`},
		{`${X%X*}`, `aXb`},
		{`${X%%X*}`, `a`},
		{`${X#?X}`, `bXc`},
		{`${X##[ab]X}`, `bXc`},
		{`${X#[!a]}`, `aXbXc`},
		{`${X%[bc]}`, `aXbX`},
		{`${X%%*}`, ``},
		{`${X#*}`, `aXbXc`},
		{`${X##nope*}`, `aXbXc`},
		{`${X#[a}`, `aXbXc`},
		{`${X#.}`, `aXbXc`},
		{`${X|upper##*X}`, `C`},
		{`${X^}`, `AXbXc`},
		{`${X^^}`, `AXBXC`},
		{`${X^^[ab]}`, `AXBXc`},
		{`${X^b}`, `aXbXc`},
		{`${X^a}`, `AXbXc`},
		{`${X,}`, `aXbXc`},
		{`${X,,}`, `axbxc`},
		{`${X,,X}`, `axbxc`},
		{`${X,X}`, `aXbXc`},
		{`${X|upper,}`, `aXBXC`},
		{`${X|upper,,[!X]}`, `aXbXc`},
		{`${X##*X|upper}`, `aXbXc`}, // the pattern is '*X|upper'
		{`${A#a really}`, ` long long string`},
		{`${A|upper#A REALLY }`, `LONG LONG STRING`},
		{`${A|upper|lower|kebab%string}`, `a-really-long-long-`},
		{`${A|upper|lower|kebab%-string}`, `a-really-long-long`},
		{`${A/long/foo|upper|lower}`, `a really foo long string`},
		{`${A//long/foo|upper}`, `A REALLY FOO FOO STRING`},
		{`${A/long/\{foo\}}`, `a really {foo} long string`},
		{`${A/long/\{\{foo\}\}}`, `a really {{foo}} long string`},
		{`${a.string}`, `foo`},
		{`$TEST{a.string|upper}`, `FOO`},
		{`$ENV{a.string}`, ``},
		{`${test::a.string|upper}`, `FOO`},
		{`${test::a.string|upper#F}`, `OO`},
		{`${test::a.string|upper#F |lower}`, `FOO`}, // prefix is 'F |lower'
		{`${test::a.string|upper%O}`, `FO`},
		{`${test::a.string|upper%O|lower}`, `FOO`}, // suffix is 'O|lower'
		{`${a.rate}`, `1 MiB/s`},
		{`${a.rate@%d}`, `1048576/s`},
		{`${a.rate@%e}`, `1Mi/s`},
		{`${a.addrport}`, `2.3.4.5:6789`},
		{`${\$.store.book[*].author}`, `jon,ken`},
		{`${yaml::\$.store.book[*].author}`, `jon,ken`},
		{`${yaml::\$\.store\.book\[\*\]\.author}`, `jon,ken`},
		{`${\$.store.book[*].price}`, `10,15.5`},
		{`${yaml::\$.store.book[*].price}`, `10,15.5`},
		{`${\$.store.book}`, `author=jon,price=10`},
		{`${yaml::\$.store.book}`, `author=jon,price=10`},
		{`${\$....}`, ``},
		{`${yaml::\$....}`, `!(ERROR: ${yaml::$....}: invalid key)`},
		{`${\$.bad.key}`, `!(ERROR: ${$.bad.key}: invalid conversion: index 0: invalid value of type map[string]interface {})`},
		{`${yaml::\$.bad.key}`, `!(ERROR: ${yaml::$.bad.key}: invalid conversion: index 0: invalid value of type map[string]interface {})`},
		{`$ERRORKEY`, `!(ERROR: $ERRORKEY: invalid)`},
		{`$ERRORKEY{}`, `!(ERROR: $ERRORKEY{}: invalid)`},
		{`$ERRORKEY{||default}`, `!(ERROR: $ERRORKEY{||default}: invalid)`},
		{`$YAML{ERRORKEY}`, `!(ERROR: $YAML{ERRORKEY}: invalid)`},
		{`${ERRORKEY}`, `!(ERROR: ${ERRORKEY}: invalid)`},
		{`${ERRORKEY||default}`, `!(ERROR: ${ERRORKEY||default}: invalid)`},
		{`${yaml::ERRORKEY}`, `!(ERROR: ${yaml::ERRORKEY}: invalid)`},
		{`${YAML::ERRORKEY}`, `!(ERROR: ${YAML::ERRORKEY}: invalid)`},
		{`${yaml::ERRORKEY||default}`, `!(ERROR: ${yaml::ERRORKEY||default}: invalid)`},
		{`${yaml::ERRORKEY||default@%d}`, `!(ERROR: ${yaml::ERRORKEY||default@%d}: invalid)`},
	}
	m := make(map[string]bool)
	for i, test := range tests {
		if m[test.v] {
			t.Fatalf("test %d: already included %q", i, test.v)
		}
		m[test.v] = true
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Logf("test: %q exp: %q", test.v, test.exp)
			ctx := &Context{
				Root:   root,
				Lookup: DefaultLookup,
				Loader: DefaultLoader,
				Override: func(typ ConfigType, key string) (any, bool, error) {
					switch {
					case typ == "my_override", key == "MY_OVERRIDE":
						switch strings.ToLower(key) {
						case "foo":
							return "bar", true, nil
						case "e":
							return "", true, nil
						}
						return "override", true, nil
					case typ == "mo_999_", key == "MO_999_":
						return "COW GOES MOO", true, nil
					case typ == "a", key == "A":
						return longstr, true, nil
					case key == "X":
						return "aXbXc", true, nil
					case key == "VERSION":
						return "v0.1.0", true, nil
					case typ == "errorkey", key == "ERRORKEY":
						return "", false, errors.New("invalid")
					case typ == AnyT, typ == YAMLT:
						switch key {
						case "$....":
							if typ == AnyT {
								return nil, false, ErrUnknownKey
							}
							return nil, false, ErrInvalidKey
						case "$.store.book[*].author":
							return []string{"jon", "ken"}, true, nil
						case "$.store.book[*].price":
							return []any{10, 15.5}, true, nil
						case "$.store.book":
							return map[string]any{
								"author": "jon",
								"price":  10,
							}, true, nil
						case "$.bad.key":
							return []map[string]any{
								{
									"author": "jon",
									"price":  10,
								},
								{
									"author": "ken",
									"price":  15.5,
								},
							}, true, nil
						}
					}
					return "", false, nil
				},
			}
			v, err := InterpolateVar(ctx, test.v)
			if err != nil {
				t.Fatalf("expected error no error, got: %v", err)
			}
			t.Logf("v: `%v` (%T)", v, v)
			s, ok := v.(string)
			if !ok {
				t.Fatalf("expected string, got: %T", v)
			}
			if s != test.exp {
				t.Errorf("expected\n%q\ngot:\n%q", test.exp, s)
			}
		})
	}
}

func init() {
	RegisterConfigLoader("test", func(ctx *Context, key string) (any, bool, error) {
		switch key {
		case "a.int":
			return 10, true, nil
		case "a.string":
			return "foo", true, nil
		case "a.rate":
			return NewRate(1*MiB, time.Second), true, nil
		case "a.addrport":
			return netip.MustParseAddrPort("2.3.4.5:6789"), true, nil
		}
		return nil, false, ErrUnknownKey
	})
}

const longstr = "a really long long string"

// TestSubstring tests the substring operator, which takes an offset and a
// length, as bash does (D50). Each value is what bash gives for
// ${X:<idx>}, with X set to the value.
func TestSubstring(t *testing.T) {
	sub := DefaultOps[":"]
	tests := []struct {
		s   string
		idx string
		exp string
		err bool
	}{
		{"aXbXc", "1:2", "Xb", false},
		{"aXbXc", "1", "XbXc", false},
		{"aXbXc", " -2", "Xc", false},
		{"aXbXc", "0:0", "", false},
		{"aXbXc", "1:-1", "XbX", false},
		{"aXbXc", "1:", "", false},
		{"aXbXc", ":2", "aX", false},
		{"aXbXc", "2:99", "bXc", false},
		{"aXbXc", "5", "", false},
		{"aXbXc", "9", "", false},
		{"aXbXc", " -9", "", false},
		{"aXbXc", " -5:2", "aX", false},
		{"héllo", "1:3", "éll", false},
		{"héllo", " -4:-1", "éll", false},
		{"", "0", "", false},
		{"aXbXc", "3:-3", "", true},
		{"aXbXc", "x", "", true},
		{"aXbXc", "1:y", "", true},
	}
	for _, test := range tests {
		t.Run(test.s+":"+test.idx, func(t *testing.T) {
			s, err := sub(test.s, test.idx)
			switch {
			case test.err && !errors.Is(err, ErrInvalidOp):
				t.Fatalf("expected %v, got: %v", ErrInvalidOp, err)
			case !test.err && err != nil:
				t.Fatalf("expected no error, got: %v", err)
			case s != test.exp:
				t.Errorf("expected %q, got: %q", test.exp, s)
			}
		})
	}
}
