package strcase

import "testing"

func TestPluralize(t *testing.T) {
	for _, test := range pluralTests() {
		t.Run(test.s, func(t *testing.T) {
			if s := Pluralize(test.s); s != test.exp {
				t.Errorf("Pluralize(%q) = %q, expected: %q", test.s, s, test.exp)
			}
			if !test.inverse {
				return
			}
			if s := Singularize(Pluralize(test.s)); s != test.s {
				t.Errorf("Singularize(Pluralize(%q)) = %q", test.s, s)
			}
		})
	}
}

func TestSingularize(t *testing.T) {
	for _, test := range singularTests() {
		t.Run(test.s, func(t *testing.T) {
			if s := Singularize(test.s); s != test.exp {
				t.Errorf("Singularize(%q) = %q, expected: %q", test.s, s, test.exp)
			}
			if !test.inverse {
				return
			}
			if s := Pluralize(Singularize(test.s)); s != test.s {
				t.Errorf("Pluralize(Singularize(%q)) = %q", test.s, s)
			}
		})
	}
}

// TestRules makes sure that each rule gives its pair, and that each form
// keeps its own form.
func TestRules(t *testing.T) {
	check := func(f func(string) string, name, s, exp string) {
		t.Helper()
		if v := f(s); v != exp {
			t.Errorf("%s(%q) = %q, expected: %q", name, s, v, exp)
		}
	}
	for _, r := range nouns {
		one, many, word := split(r)
		check(Pluralize, "Pluralize", one, many)
		check(Pluralize, "Pluralize", many, many)
		// a rule for a whole word wins over a rule for the end of a word
		if _, ok := inflections().singular.words[many]; ok && !word {
			continue
		}
		check(Singularize, "Singularize", many, one)
		check(Singularize, "Singularize", one, one)
	}
	for _, r := range toPlural {
		one, many, _ := split(r)
		check(Pluralize, "Pluralize", one, many)
		check(Pluralize, "Pluralize", many, many)
		check(Singularize, "Singularize", one, one)
	}
	for _, r := range toSingular {
		one, many, _ := split(r)
		check(Singularize, "Singularize", many, one)
		check(Singularize, "Singularize", one, one)
		check(Pluralize, "Pluralize", many, many)
	}
	for _, s := range invariant {
		if s[0] == '^' {
			s = s[1:]
		}
		check(Pluralize, "Pluralize", s, s)
		check(Singularize, "Singularize", s, s)
	}
}

func BenchmarkPluralize(b *testing.B) {
	tests := pluralTests()
	for b.Loop() {
		for _, test := range tests {
			_ = Pluralize(test.s)
		}
	}
}

func BenchmarkSingularize(b *testing.B) {
	tests := singularTests()
	for b.Loop() {
		for _, test := range tests {
			_ = Singularize(test.s)
		}
	}
}

// inflectTest is a test of Pluralize or Singularize. When inverse is true,
// the other func gives back s.
type inflectTest struct {
	s, exp  string
	inverse bool
}

// pluralTests returns the tests of Pluralize. The first group is the tests
// of github.com/kenshaw/inflector.
func pluralTests() []inflectTest {
	return []inflectTest{
		{"categoria", "categorias", true},
		{"house", "houses", true},
		{"powerhouse", "powerhouses", true},
		{"Bus", "Buses", true},
		{"bus", "buses", true},
		{"menu", "menus", true},
		{"news", "news", true},
		{"food_menu", "food_menus", true},
		{"Menu", "Menus", true},
		{"FoodMenu", "FoodMenus", true},
		{"quiz", "quizzes", true},
		{"matrix_row", "matrix_rows", true},
		{"matrix", "matrices", true},
		{"vertex", "vertices", true},
		{"index", "indices", true},
		{"Alias", "Aliases", true},
		{"Aliases", "Aliases", false},
		{"Media", "Media", true},
		{"NodeMedia", "NodeMedia", true},
		{"alumnus", "alumni", true},
		{"bacillus", "bacilli", true},
		{"cactus", "cacti", true},
		{"focus", "foci", true},
		{"fungus", "fungi", true},
		{"nucleus", "nuclei", true},
		{"octopus", "octopuses", true},
		{"radius", "radii", true},
		{"stimulus", "stimuli", true},
		{"syllabus", "syllabi", true},
		{"terminus", "termini", true},
		{"virus", "viri", true},
		{"person", "people", true},
		{"people", "people", false},
		{"glove", "gloves", true},
		{"crisis", "crises", true},
		{"tax", "taxes", true},
		{"wave", "waves", true},
		{"bureau", "bureaus", true},
		{"cafe", "cafes", true},
		{"roof", "roofs", true},
		{"foe", "foes", true},
		{"cookie", "cookies", true},
		{"wolf", "wolves", true},
		{"thief", "thieves", true},
		{"potato", "potatoes", true},
		{"hero", "heroes", true},
		{"buffalo", "buffalo", true},
		{"tooth", "teeth", true},
		{"goose", "geese", true},
		{"foot", "feet", true},
		{"objective", "objectives", true},
		{"specie", "species", false},
		{"species", "species", true},
		{"chive", "chives", true},
		{"", "", true},
		// more cases
		{"user", "users", true},
		{"user_account", "user_accounts", true},
		{"UserAccount", "UserAccounts", true},
		{"USER_ACCOUNT", "USER_ACCOUNTS", true},
		{"category", "categories", true},
		{"Category", "Categories", true},
		{"day", "days", true},
		{"key", "keys", true},
		{"query", "queries", true},
		{"soliloquy", "soliloquies", true},
		{"human", "humans", true},
		{"woman", "women", true},
		{"men", "men", false},
		{"specimen", "specimens", true},
		{"box", "boxes", true},
		{"ox", "oxen", true},
		{"MuskOx", "MuskOxen", true},
		{"mouse", "mice", true},
		{"blouse", "blouses", true},
		{"price", "prices", true},
		{"slice", "slices", true},
		{"grandchild", "grandchildren", true},
		{"salesperson", "salespeople", true},
		{"leaf", "leaves", true},
		{"knife", "knives", true},
		{"chief", "chiefs", true},
		{"stomach", "stomachs", true},
		{"church", "churches", true},
		{"photo", "photos", true},
		{"status", "statuses", true},
		{"address", "addresses", true},
		{"analysis", "analyses", true},
		{"criterion", "criteria", true},
		{"schema", "schemas", true},
		{"ID", "IDs", true},
		{"UserID", "UserIDs", true},
		{"SERVER_ID", "SERVER_IDS", true},
		{"APIs", "APIs", false},
		{"cpu", "cpus", true},
		{"dns", "dns", false},
		{"HTTPS", "HTTPS", false},
		{"user2", "user2", false},
	}
}

// singularTests returns the tests of Singularize. The first group is the
// tests of github.com/kenshaw/inflector.
func singularTests() []inflectTest {
	return []inflectTest{
		{"categorias", "categoria", true},
		{"menus", "menu", true},
		{"news", "news", true},
		{"food_menus", "food_menu", true},
		{"Menus", "Menu", true},
		{"FoodMenus", "FoodMenu", true},
		{"houses", "house", true},
		{"powerhouses", "powerhouse", true},
		{"quizzes", "quiz", true},
		{"Buses", "Bus", true},
		{"buses", "bus", true},
		{"matrix_rows", "matrix_row", true},
		{"matrices", "matrix", true},
		{"vertices", "vertex", true},
		{"indices", "index", true},
		{"Aliases", "Alias", true},
		{"Alias", "Alias", false},
		{"Media", "Media", true},
		{"NodeMedia", "NodeMedia", true},
		{"alumni", "alumnus", true},
		{"bacilli", "bacillus", true},
		{"cacti", "cactus", true},
		{"foci", "focus", true},
		{"fungi", "fungus", true},
		{"nuclei", "nucleus", true},
		{"octopuses", "octopus", true},
		{"radii", "radius", true},
		{"stimuli", "stimulus", true},
		{"syllabi", "syllabus", true},
		{"termini", "terminus", true},
		{"viri", "virus", true},
		{"people", "person", true},
		{"gloves", "glove", true},
		{"doves", "dove", true},
		{"lives", "life", true},
		{"knives", "knife", true},
		{"wolves", "wolf", true},
		{"slaves", "slave", true},
		{"shelves", "shelf", true},
		{"taxis", "taxi", true},
		{"taxes", "tax", true},
		{"Taxes", "Tax", true},
		{"AwesomeTaxes", "AwesomeTax", true},
		{"faxes", "fax", true},
		{"waxes", "wax", true},
		{"niches", "niche", true},
		{"waves", "wave", true},
		{"bureaus", "bureau", true},
		{"genetic_analyses", "genetic_analysis", true},
		{"doctor_diagnoses", "doctor_diagnosis", true},
		{"parentheses", "parenthesis", true},
		{"Causes", "Cause", true},
		{"colossuses", "colossus", true},
		{"diagnoses", "diagnosis", true},
		{"bases", "basis", true},
		{"analyses", "analysis", true},
		{"curves", "curve", true},
		{"cafes", "cafe", true},
		{"roofs", "roof", true},
		{"foes", "foe", true},
		{"databases", "database", true},
		{"cookies", "cookie", true},
		{"thieves", "thief", true},
		{"potatoes", "potato", true},
		{"heroes", "hero", true},
		{"buffalos", "buffalo", false},
		{"babies", "baby", true},
		{"teeth", "tooth", true},
		{"geese", "goose", true},
		{"feet", "foot", true},
		{"objectives", "objective", true},
		{"species", "species", true},
		{"", "", true},
		// more cases
		{"users", "user", true},
		{"UserAccounts", "UserAccount", true},
		{"USER_ACCOUNTS", "USER_ACCOUNT", true},
		{"queries", "query", true},
		{"galleries", "gallery", true},
		{"parties", "party", true},
		{"ties", "tie", true},
		{"movies", "movie", true},
		{"women", "woman", true},
		{"specimen", "specimen", false},
		{"mice", "mouse", true},
		{"slice", "slice", false},
		{"prices", "price", true},
		{"boxes", "box", true},
		{"oxen", "ox", true},
		{"leaves", "leaf", true},
		{"olives", "olive", true},
		{"valves", "valve", true},
		{"shoes", "shoe", true},
		{"tomatoes", "tomato", true},
		{"statuses", "status", true},
		{"status", "status", false},
		{"abuses", "abuse", true},
		{"addresses", "address", true},
		{"address", "address", false},
		{"sizes", "size", true},
		{"waltzes", "waltz", true},
		{"crises", "crisis", true},
		{"criteria", "criterion", true},
		{"data", "data", true},
		{"IDs", "ID", true},
		{"UserIDs", "UserID", true},
		{"SERVER_IDS", "SERVER_ID", true},
		{"ids", "id", true},
		{"cpus", "cpu", true},
		{"uis", "ui", true},
		{"apis", "api", true},
		{"dns", "dns", false},
		{"kiwis", "kiwi", true},
		{"emojis", "emoji", true},
	}
}
