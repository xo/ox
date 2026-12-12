package strcase

import (
	"strings"
	"sync"
	"unicode/utf8"
)

// Pluralize returns s with its last word in the plural, with the default
// initialisms. See [Initialisms.Pluralize].
func Pluralize(s string) string {
	return Defaults.Pluralize(s)
}

// Singularize returns s with its last word in the singular, with the default
// initialisms. See [Initialisms.Singularize].
func Singularize(s string) string {
	return Defaults.Singularize(s)
}

// Pluralize returns s with its last word in the plural.
//
// The last word of s is the last run of lower case letters, with the capital
// letter before it, or the last run of capital letters. So the last word of
// "food_menu", "FoodMenu" and "FOOD_MENU" is "menu", "Menu" and "MENU". The
// plural keeps the case of the word: "food_menus", "FoodMenus" and
// "FOOD_MENUS".
//
// A word that is already a plural does not change. An initialism, such as
// "ID", gets a lower case s, as in "UserIDs".
func (ini *Initialisms) Pluralize(s string) string {
	return ini.inflect(s, true)
}

// Singularize returns s with its last word in the singular. It finds the last
// word as [Initialisms.Pluralize] does.
//
// A word that is already a singular does not change. The plural of an
// initialism, such as "IDs" or "IDS", loses its s.
func (ini *Initialisms) Singularize(s string) string {
	return ini.inflect(s, false)
}

// wordCase is the case of the last word of an identifier.
type wordCase int

// wordCase values.
const (
	// caseNone is a string that does not end with a letter.
	caseNone wordCase = iota
	// caseLower is a word in lower case, such as "menu".
	caseLower
	// caseTitle is a word with a capital first letter, such as "Menu".
	caseTitle
	// caseUpper is a word in capital letters, such as "MENU".
	caseUpper
	// casePlural is the plural of an initialism, such as "IDs".
	casePlural
)

// inflect returns s with its last word in the plural or the singular.
func (ini *Initialisms) inflect(s string, plural bool) string {
	start, wc := lastWord(s)
	w := s[start:]
	switch wc {
	case caseNone:
		return s
	case casePlural:
		if plural {
			return s
		}
		return s[:len(s)-1]
	}
	if ini != nil {
		if v, ok := ini.initialism(s, w, wc, plural); ok {
			return v
		}
	}
	var buf [64]byte
	lw := lower(buf[:0], w)
	inf := inflections()
	tab := inf.singular
	if plural {
		tab = inf.plural
	}
	i, v, ok := tab.lookup(lw)
	if !ok {
		last := lw[len(lw)-1]
		switch {
		case plural && last == 's', !plural && (last != 's' || len(lw) == 1):
			return s
		case plural:
			i, v = len(lw), "s"
		default:
			i, v = len(lw)-1, ""
		}
	}
	if string(lw[i:]) == v {
		return s
	}
	var b strings.Builder
	b.Grow(start + i + len(v))
	b.WriteString(s[:start+i])
	switch {
	case wc == caseUpper:
		for j := range len(v) {
			b.WriteByte(toUpper(v[j]))
		}
	case wc == caseTitle && i == 0 && v != "":
		b.WriteByte(toUpper(v[0]))
		b.WriteString(v[1:])
	default:
		b.WriteString(v)
	}
	return b.String()
}

// initialism returns s with w, its last word, in the plural or the singular,
// when w is an initialism or the plural of one. It returns false when w is
// neither.
func (ini *Initialisms) initialism(s, w string, wc wordCase, plural bool) (string, bool) {
	if wc == caseUpper {
		// the end of a run of capitals can be an initialism, as in "UserID"
		if i, v, ok := ini.suffix(w); ok {
			switch {
			case v != w[i:]:
				// a plural, such as IDS
				if plural {
					return s, true
				}
				return s[:len(s)-1], true
			case !plural || w[len(w)-1] == 'S':
				return s, true
			case len(s) == len(w) || hasLower(s):
				return s + "s", true
			}
			// all of s is in capitals, as in SERVER_ID
			return s + "S", true
		}
		if !plural && 2 < len(w) && w[len(w)-1] == 'S' {
			if _, _, ok := ini.suffix(w[:len(w)-1]); ok {
				return s[:len(s)-1], true
			}
		}
		return "", false
	}
	// a word in lower case is an initialism only when all of it is one, so
	// that "ids" and "cpus" are plurals, and "dns" is not
	if w[len(w)-1] != 's' || ini.max+1 < len(w) {
		return "", false
	}
	var buf [16]byte
	up := upper(buf[:0], w)
	if v, ok := ini.known[string(up)]; ok {
		if plural || v == string(up) {
			return s, true
		}
		return s[:len(s)-1], true
	}
	if _, ok := ini.known[string(up[:len(up)-1])]; ok && !plural {
		return s[:len(s)-1], true
	}
	return "", false
}

// suffix returns the start and the value of the longest initialism at the
// end of w, a word in capitals.
func (ini *Initialisms) suffix(w string) (int, string, bool) {
	for i := max(0, len(w)-ini.max); i <= len(w)-2; i++ {
		if v, ok := ini.known[w[i:]]; ok {
			return i, v, true
		}
	}
	return 0, "", false
}

// lastWord returns the start of the last word of s, and its case.
func lastWord(s string) (int, wordCase) {
	i := len(s)
	for 0 < i && isLower(s[i-1]) {
		i--
	}
	switch {
	case i < len(s) && 0 < i && isUpper(s[i-1]):
		j := i - 1
		for 0 < j && isUpper(s[j-1]) {
			j--
		}
		if s[i:] == "s" && 1 < i-j {
			return j, casePlural
		}
		return i - 1, caseTitle
	case i < len(s):
		return i, caseLower
	}
	for 0 < i && isUpper(s[i-1]) {
		i--
	}
	if i == len(s) {
		return i, caseNone
	}
	return i, caseUpper
}

// inflection holds the rules for one direction, from the singular to the
// plural or from the plural to the singular. The rule for the longest end of
// a word wins, so that "mongoose" wins over "goose".
type inflection struct {
	// words holds the rules for a whole word.
	words map[string]string
	// suffixes holds the rules for the end of a word.
	suffixes map[string]string
	// max is the length of the longest key in suffixes.
	max int
}

// lookup returns the start of the end of w that changes, and its
// replacement. w is in lower case.
func (inf *inflection) lookup(w []byte) (int, string, bool) {
	if v, ok := inf.words[string(w)]; ok {
		return 0, v, true
	}
	for i := max(0, len(w)-inf.max); i < len(w); i++ {
		if v, ok := inf.suffixes[string(w[i:])]; ok {
			return i, v, true
		}
	}
	return 0, "", false
}

// add adds the rule from k to v. A key that starts with ^ is a whole word. A
// rule that keeps a form, from self, does not replace a rule.
func (inf *inflection) add(k, v string, word, self bool) {
	m := inf.suffixes
	if word {
		m = inf.words
	}
	if prev, ok := m[k]; ok {
		if !self && prev != v {
			panic("strcase: two inflections of " + k + ": " + prev + " and " + v)
		}
		return
	}
	m[k] = v
	if !word {
		inf.max = max(inf.max, len(k))
	}
}

// inflections returns the rules, which it builds on the first call.
var inflections = sync.OnceValue(func() *struct{ plural, singular *inflection } {
	plural := &inflection{words: make(map[string]string), suffixes: make(map[string]string)}
	singular := &inflection{words: make(map[string]string), suffixes: make(map[string]string)}
	for _, r := range nouns {
		one, many, word := split(r)
		plural.add(one, many, word, false)
		singular.add(many, one, word, false)
	}
	for _, r := range toPlural {
		one, many, word := split(r)
		plural.add(one, many, word, false)
	}
	for _, r := range toSingular {
		one, many, word := split(r)
		singular.add(many, one, word, false)
	}
	for _, s := range invariant {
		word := s[0] == '^'
		if word {
			s = s[1:]
		}
		plural.add(s, s, word, false)
		singular.add(s, s, word, false)
	}
	// a word that is already in the form that a rule gives keeps it
	for _, rules := range [][][2]string{nouns, toPlural, toSingular} {
		for _, r := range rules {
			one, many, word := split(r)
			plural.add(many, many, word, true)
			singular.add(one, one, word, true)
		}
	}
	return &struct{ plural, singular *inflection }{plural, singular}
})

// split returns the singular and the plural of a rule, and whether the rule
// is for a whole word.
func split(r [2]string) (string, string, bool) {
	if r[0][0] == '^' {
		return r[0][1:], r[1], true
	}
	return r[0], r[1], false
}

// lower appends s in lower case to dst.
func lower(dst []byte, s string) []byte {
	for i := range len(s) {
		c := s[i]
		if isUpper(c) {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

// upper appends s in upper case to dst.
func upper(dst []byte, s string) []byte {
	for i := range len(s) {
		dst = append(dst, toUpper(s[i]))
	}
	return dst
}

// toUpper returns c in upper case.
func toUpper(c byte) byte {
	if 'a' <= c && c <= 'z' {
		return c - ('a' - 'A')
	}
	return c
}

// isLower returns true when c is a lower case letter. A byte of a multibyte
// rune counts as a lower case letter, so that a word such as "café" is one
// word.
func isLower(c byte) bool {
	return 'a' <= c && c <= 'z' || utf8.RuneSelf <= c
}

// isUpper returns true when c is an upper case letter.
func isUpper(c byte) bool {
	return 'A' <= c && c <= 'Z'
}

// hasLower returns true when s has a lower case letter.
func hasLower(s string) bool {
	for i := range len(s) {
		if 'a' <= s[i] && s[i] <= 'z' {
			return true
		}
	}
	return false
}

// nouns are the pairs of a singular and its plural, which change in both
// directions. A pair whose singular starts with ^ matches a whole word. Every
// other pair matches the end of a word, so that "man" and "men" also give
// "woman" and "women". The longest match wins, so that "human" and "humans"
// win over "man" and "men".
//
// Each form of a pair also keeps its own form: the plural of "men" is "men",
// and the singular of "status" is "status".
var nouns = [][2]string{
	// irregular plurals
	{"^ox", "oxen"},
	{"child", "children"},
	{"person", "people"},
	{"man", "men"},
	{"woman", "women"},
	{"yeoman", "yeomen"},
	{"tooth", "teeth"},
	{"foot", "feet"},
	{"goose", "geese"},
	{"mongoose", "mongooses"},
	{"mouse", "mice"},
	{"louse", "lice"},
	{"blouse", "blouses"},
	// words that end in "man", and are not a man
	{"human", "humans"},
	{"german", "germans"},
	{"shaman", "shamans"},
	{"talisman", "talismans"},
	{"caiman", "caimans"},
	{"ottoman", "ottomans"},
	{"roman", "romans"},
	{"norman", "normans"},
	{"doberman", "dobermans"},
	// words that end in "men", and are singular
	{"imen", "imens"},
	{"omen", "omens"},
	{"amen", "amens"},
	{"umen", "umens"},
	{"hymen", "hymens"},
	// words from Latin and Greek
	{"alumnus", "alumni"},
	{"bacillus", "bacilli"},
	{"cactus", "cacti"},
	{"focus", "foci"},
	{"fungus", "fungi"},
	{"locus", "loci"},
	{"nucleus", "nuclei"},
	{"radius", "radii"},
	{"stimulus", "stimuli"},
	{"syllabus", "syllabi"},
	{"terminus", "termini"},
	{"virus", "viri"},
	{"genus", "genera"},
	{"corpus", "corpora"},
	{"mythos", "mythoi"},
	{"numen", "numina"},
	{"graffito", "graffiti"},
	{"testis", "testes"},
	{"alga", "algae"},
	{"alumna", "alumnae"},
	{"larva", "larvae"},
	{"vertebra", "vertebrae"},
	{"addendum", "addenda"},
	{"bacterium", "bacteria"},
	{"curriculum", "curricula"},
	{"erratum", "errata"},
	{"memorandum", "memoranda"},
	{"millennium", "millennia"},
	{"stratum", "strata"},
	{"automaton", "automata"},
	{"criterion", "criteria"},
	{"phenomenon", "phenomena"},
	{"trix", "trices"},
	{"rtex", "rtices"},
	{"apex", "apices"},
	{"codex", "codices"},
	{"index", "indices"},
	{"appendix", "appendices"},
	{"helix", "helices"},
	{"radix", "radices"},
	{"ysis", "yses"},
	{"thesis", "theses"},
	{"gnosis", "gnoses"},
	{"crisis", "crises"},
	{"oasis", "oases"},
	{"emphasis", "emphases"},
	{"synopsis", "synopses"},
	{"neurosis", "neuroses"},
	{"psychosis", "psychoses"},
	{"^axis", "axes"},
	{"^basis", "bases"},
	// singular words that end in s
	{"ss", "sses"},
	{"us", "uses"},
	{"alias", "aliases"},
	{"atlas", "atlases"},
	{"bias", "biases"},
	{"canvas", "canvases"},
	{"^gas", "gases"},
	{"pancreas", "pancreases"},
	{"lens", "lenses"},
	{"marquis", "marquises"},
	// words that end in "use", and are not "us" with an e
	{"ause", "auses"},
	{"ouse", "ouses"},
	{"euse", "euses"},
	{"^use", "uses"},
	{"abuse", "abuses"},
	{"excuse", "excuses"},
	{"fuse", "fuses"},
	{"muse", "muses"},
	{"misuse", "misuses"},
	{"disuse", "disuses"},
	{"overuse", "overuses"},
	{"recluse", "recluses"},
	{"^ruse", "ruses"},
	// words that end in u
	{"eau", "eaus"},
	{"bayou", "bayous"},
	{"^emu", "emus"},
	{"^gnu", "gnus"},
	{"guru", "gurus"},
	{"haiku", "haikus"},
	{"kudzu", "kudzus"},
	{"menu", "menus"},
	{"sku", "skus"},
	{"tofu", "tofus"},
	{"tutu", "tutus"},
	// words that end in a sibilant
	{"ch", "ches"},
	{"sh", "shes"},
	{"x", "xes"},
	{"zz", "zzes"},
	{"tz", "tzes"},
	{"quiz", "quizzes"},
	{"whiz", "whizzes"},
	{"fez", "fezzes"},
	// words that end in "che", and words that end in "ch" with the sound k
	{"ache", "aches"},
	{"each", "eaches"},
	{"oach", "oaches"},
	{"niche", "niches"},
	{"cliche", "cliches"},
	{"creche", "creches"},
	{"psyche", "psyches"},
	{"quiche", "quiches"},
	{"epoch", "epochs"},
	{"loch", "lochs"},
	{"stomach", "stomachs"},
	{"tech", "techs"},
	{"narch", "narchs"},
	{"iarch", "iarchs"},
	{"garch", "garchs"},
	// words that end in y
	{"y", "ies"},
	{"ay", "ays"},
	{"ey", "eys"},
	{"oy", "oys"},
	{"uy", "uys"},
	{"quy", "quies"},
	// words that end in "ie"
	{"auntie", "aunties"},
	{"beanie", "beanies"},
	{"birdie", "birdies"},
	{"boogie", "boogies"},
	{"bookie", "bookies"},
	{"bowtie", "bowties"},
	{"brasserie", "brasseries"},
	{"brownie", "brownies"},
	{"budgie", "budgies"},
	{"caddie", "caddies"},
	{"calorie", "calories"},
	{"collie", "collies"},
	{"cookie", "cookies"},
	{"coterie", "coteries"},
	{"cutie", "cuties"},
	{"^die", "dies"},
	{"doggie", "doggies"},
	{"eyrie", "eyries"},
	{"faerie", "faeries"},
	{"foodie", "foodies"},
	{"freebie", "freebies"},
	{"^genie", "genies"},
	{"goalie", "goalies"},
	{"goodie", "goodies"},
	{"groupie", "groupies"},
	{"hippie", "hippies"},
	{"hoodie", "hoodies"},
	{"hottie", "hotties"},
	{"junkie", "junkies"},
	{"kiddie", "kiddies"},
	{"^lie", "lies"},
	{"magpie", "magpies"},
	{"menagerie", "menageries"},
	{"movie", "movies"},
	{"necktie", "neckties"},
	{"newbie", "newbies"},
	{"nightie", "nighties"},
	{"oldie", "oldies"},
	{"patisserie", "patisseries"},
	{"^pie", "pies"},
	{"pinkie", "pinkies"},
	{"pixie", "pixies"},
	{"prairie", "prairies"},
	{"quickie", "quickies"},
	{"reverie", "reveries"},
	{"roadie", "roadies"},
	{"rookie", "rookies"},
	{"rotisserie", "rotisseries"},
	{"selfie", "selfies"},
	{"smoothie", "smoothies"},
	{"sortie", "sorties"},
	{"sweetie", "sweeties"},
	{"talkie", "talkies"},
	{"techie", "techies"},
	{"^tie", "ties"},
	{"veggie", "veggies"},
	{"yuppie", "yuppies"},
	{"zombie", "zombies"},
	// words that end in f or "fe"
	{"lf", "lves"},
	{"eaf", "eaves"},
	{"arf", "arves"},
	{"loaf", "loaves"},
	{"thief", "thieves"},
	{"hoof", "hooves"},
	{"knife", "knives"},
	{"life", "lives"},
	{"wife", "wives"},
	{"golf", "golfs"},
	{"gulf", "gulfs"},
	{"olive", "olives"},
	{"salve", "salves"},
	{"sieve", "sieves"},
	{"valve", "valves"},
	{"weave", "weaves"},
	// words that end in o, and take "es"
	{"cargo", "cargoes"},
	{"domino", "dominoes"},
	{"echo", "echoes"},
	{"embargo", "embargoes"},
	{"grotto", "grottoes"},
	{"hero", "heroes"},
	{"mango", "mangoes"},
	{"mosquito", "mosquitoes"},
	{"motto", "mottoes"},
	{"potato", "potatoes"},
	{"tomato", "tomatoes"},
	{"tornado", "tornadoes"},
	{"torpedo", "torpedoes"},
	{"veto", "vetoes"},
	{"volcano", "volcanoes"},
	// words that end in "oe"
	{"aloe", "aloes"},
	{"canoe", "canoes"},
	{"doe", "does"},
	{"floe", "floes"},
	{"foe", "foes"},
	{"hoe", "hoes"},
	{"oboe", "oboes"},
	{"roe", "roes"},
	{"shoe", "shoes"},
	{"sloe", "sloes"},
	{"throe", "throes"},
	{"toe", "toes"},
	{"woe", "woes"},
	// words that end in "ese", "lice" or "mice", and are not invariant
	{"cheese", "cheeses"},
	{"diocese", "dioceses"},
	{"alice", "alices"},
	{"plice", "plices"},
	{"slice", "slices"},
}

// toPlural are the pairs of a singular and its plural that change only to
// the plural. The singular of the plural is the work of another rule, or of
// the default, which removes the s.
var toPlural = [][2]string{
	{"datum", "data"},
	{"medium", "media"},
	{"ife", "ives"},
	{"is", "ises"},
	{"sis", "ses"},
	{"xis", "xes"},
	{"z", "zes"},
}

// toSingular are the pairs of a singular and its plural that change only to
// the singular. The plural of the singular is the work of another rule, or of
// the default, which adds an s.
var toSingular = [][2]string{
	{"o", "oes"},
	{"ze", "zes"},
	{"eau", "eaux"},
	{"virus", "virii"},
	{"money", "monies"},
	{"antenna", "antennae"},
	{"formula", "formulae"},
	{"nebula", "nebulae"},
	// words that end in i
	{"ami", "amis"},
	{"ini", "inis"},
	{"ji", "jis"},
	{"ki", "kis"},
	{"pi", "pis"},
	{"ui", "uis"},
	{"alibi", "alibis"},
	{"chili", "chilis"},
	{"deli", "delis"},
	{"kiwi", "kiwis"},
	{"rabbi", "rabbis"},
	{"safari", "safaris"},
	{"^semi", "semis"},
	{"^taxi", "taxis"},
	{"yeti", "yetis"},
}

// invariant are the words that are the same in the singular and the plural.
// A word that starts with ^ matches a whole word. Every other word matches
// the end of a word.
var invariant = []string{
	// the ends of words
	"aircraft",
	"data",
	"deer",
	"ese",
	"fish",
	"measles",
	"media",
	"ois",
	"pox",
	"sheep",
	"ware",
	// mass nouns, and words that are only plural
	"advice",
	"athletics",
	"baggage",
	"buffalo",
	"economics",
	"electronics",
	"equipment",
	"evidence",
	"feedback",
	"furniture",
	"headquarters",
	"homework",
	"information",
	"knowledge",
	"linguistics",
	"logistics",
	"luggage",
	"mathematics",
	"music",
	"offspring",
	"physics",
	"pumice",
	"research",
	"scissors",
	"series",
	"species",
	"traffic",
	"wildebeest",
	// whole words
	"^bison",
	"^bream",
	"^breeches",
	"^britches",
	"^cantus",
	"^carp",
	"^caries",
	"^chaos",
	"^chassis",
	"^clippers",
	"^clothes",
	"^cod",
	"^coitus",
	"^contretemps",
	"^corps",
	"^debris",
	"^diabetes",
	"^djinn",
	"^eland",
	"^elk",
	"^ethos",
	"^flounder",
	"^gallows",
	"^herpes",
	"^hijinks",
	"^hovercraft",
	"^innings",
	"^jackanapes",
	"^jeans",
	"^kudos",
	"^mackerel",
	"^mews",
	"^moose",
	"^mumps",
	"^news",
	"^nexus",
	"^pajamas",
	"^pants",
	"^pathos",
	"^pincers",
	"^pliers",
	"^police",
	"^proceedings",
	"^rabies",
	"^rhinoceros",
	"^rice",
	"^salmon",
	"^scabies",
	"^semen",
	"^shears",
	"^siemens",
	"^spacecraft",
	"^swine",
	"^tongs",
	"^trousers",
	"^trout",
	"^tuna",
	"^watercraft",
	"^whiting",
}
