package web

import (
	"io"
	"net/http"
	"strconv"
	"strings"
)

// A translator belongs to one request. No global language is mutated by a request.
type translator func(string, ...any) string

func translate(language, key string, args ...any) string {
	if text, ok := catalogs[language][key]; ok {
		return formatText(text, args...)
	}
	return T(key, args...)
}

func translatorFor(language string) translator {
	return func(key string, args ...any) string { return translate(language, key, args...) }
}

// requestLanguage negotiates the language of a page from the cookie or the browser's preferences. The shipped catalog has only
// English, so the answer is always "en"; a test fixture may add another catalog and ask for it.
func requestLanguage(r *http.Request) string {
	if c, err := r.Cookie("mcp_language"); err == nil && supportedLanguage(c.Value) {
		return c.Value
	}
	best, quality := defaultLanguage, 0.0
	for _, preference := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		parts := strings.Split(strings.TrimSpace(preference), ";")
		language := strings.ToLower(strings.Split(parts[0], "-")[0])
		if !supportedLanguage(language) {
			continue
		}
		q := 1.0
		for _, parameter := range parts[1:] {
			parameter = strings.TrimSpace(parameter)
			if strings.HasPrefix(parameter, "q=") {
				value, err := strconv.ParseFloat(strings.TrimPrefix(parameter, "q="), 64)
				if err != nil || value < 0 || value > 1 {
					q = 0
				} else {
					q = value
				}
			}
		}
		if q > quality {
			best, quality = language, q
		}
	}
	return best
}

func translatorForRequest(r *http.Request) translator { return translatorFor(requestLanguage(r)) }

func writerLanguage(w io.Writer) string {
	if h, ok := w.(interface{ Header() http.Header }); ok && supportedLanguage(h.Header().Get("Content-Language")) {
		return h.Header().Get("Content-Language")
	}
	return defaultLanguage
}

// defaultLanguage is the one language of the panel, for pages drawn inside and outside a request.
const defaultLanguage = "en"

// globalLanguage is the language of T, the translator of text made outside a request.
var globalLanguage = defaultLanguage

func translatorForWriter(w io.Writer) translator { return translatorFor(writerLanguage(w)) }
