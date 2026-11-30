package web

import (
	"strings"
	"testing"
)

func TestEnglishCatalogIsComplete(t *testing.T) {
	for key, text := range en {
		if key == "" || text == "" {
			t.Errorf("incomplete English catalog entry %q", key)
		}
	}
	for name := range pages {
		if _, ok := en["page."+name]; !ok {
			t.Errorf("page %q has no English title", name)
		}
	}
}

func TestCatalogFallbackIsTheKey(t *testing.T) {
	if got := T("missing.key"); got != "missing.key" {
		t.Errorf("fallback: %s", got)
	}
	if got := translate("en", "login.locked", 42); !strings.Contains(got, "42") {
		t.Errorf("English message: %s", got)
	}
}
