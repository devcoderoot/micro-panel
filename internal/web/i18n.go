package web

import "fmt"

// en is the only catalog: the panel speaks English. Each area of the panel has one file, i18n_en_<area>.go, holding its keys.
// HTTP handlers and templates use a request-local translator; T is used for text made outside a request. A missing key falls back
// to the key itself. Text that comes from the mcp commands themselves (the output of an operation) is not translated.
var en = map[string]string{}

// catalogs maps a language code to its catalog. Only English is kept, but the map stays because callers look up by language.
var catalogs = map[string]map[string]string{"en": en}

// language is one language of the panel: its code, the short label of narrow screens and its own name.
type language struct{ Code, Short, Name string }

// languages are the languages of the panel, in the order a switcher would show them.
var languages = []language{
	{"en", "EN", "English"},
}

func supportedLanguage(code string) bool {
	_, ok := catalogs[code]
	return ok
}

func languageOf(code string) language { return languages[0] }

// T returns the text for key, filled in with args when there are any. Only English is shipped; a catalog added by a test
// fixture is looked up too, so the wording of the older tests stays checked.
func T(key string, args ...any) string {
	s, ok := catalogs[globalLanguage][key]
	if !ok {
		s, ok = en[key]
	}
	if !ok {
		return key
	}
	return formatText(s, args...)
}

func formatText(s string, args ...any) string {
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}
