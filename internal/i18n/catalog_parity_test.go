package i18n

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// parityLocales are the catalogs that must track English. vi and zh are
// complete, so they carry no baseline entries; ko and ru are still partially
// translated, and their known gaps live in the baseline file below.
var parityLocales = []string{LocaleVI, LocaleZH, LocaleKO, LocaleRU}

const parityBaselinePath = "testdata/catalog_parity_baseline.json"

// updateParityBaseline rewrites the baseline from the current catalogs.
// Regenerate with:
//
//	go test ./internal/i18n/ -run TestCatalogKeySetParity -update-i18n-baseline
var updateParityBaseline = flag.Bool(
	"update-i18n-baseline", false, "rewrite "+parityBaselinePath+" from the current catalogs",
)

// TestCatalogKeySetParity guards against catalog keys that exist in some
// locales but not others. A missing key resolves to the English string, so the
// gap only shows up as an untranslated message in production. Per-domain tests
// (git, telegram) cover a hand-listed subset; this one compares whole catalogs.
//
// Keys missing today are recorded in the baseline so a translation in progress
// does not fail the build, while a key that disappears from a catalog does:
// adding a key to English without the other locales fails here until the key is
// translated or deliberately added to the baseline.
func TestCatalogKeySetParity(t *testing.T) {
	en := catalogs[LocaleEN]
	if len(en) == 0 {
		t.Fatal("english catalog is empty; registration broke")
	}

	current := make(map[string][]string, len(parityLocales))
	for _, locale := range parityLocales {
		cat := catalogs[locale]
		if len(cat) == 0 {
			t.Errorf("locale=%s has no catalog registered", locale)
			continue
		}
		var missing, unknown []string
		for key := range en {
			if _, ok := cat[key]; !ok {
				missing = append(missing, key)
			}
		}
		for key := range cat {
			if _, ok := en[key]; !ok {
				unknown = append(unknown, key)
			}
		}
		sort.Strings(missing)
		sort.Strings(unknown)
		if len(unknown) > 0 {
			t.Errorf("locale=%s defines %d keys absent from en: %s", locale, len(unknown), summarizeKeys(unknown))
		}
		current[locale] = missing
	}

	if *updateParityBaseline {
		writeParityBaseline(t, current)
		return
	}

	baseline := readParityBaseline(t)
	for _, locale := range parityLocales {
		missing := current[locale]
		known := make(map[string]bool, len(baseline[locale]))
		for _, key := range baseline[locale] {
			known[key] = true
		}
		missingSet := make(map[string]bool, len(missing))
		for _, key := range missing {
			missingSet[key] = true
		}

		var regressed, stale []string
		for _, key := range missing {
			if !known[key] {
				regressed = append(regressed, key)
			}
		}
		for _, key := range baseline[locale] {
			if !missingSet[key] {
				stale = append(stale, key)
			}
		}
		if len(regressed) > 0 {
			t.Errorf("locale=%s is missing %d keys that are not in the baseline: %s\n"+
				"translate them, or record them with: go test ./internal/i18n/ -run TestCatalogKeySetParity -update-i18n-baseline",
				locale, len(regressed), summarizeKeys(regressed))
		}
		if len(stale) > 0 {
			t.Errorf("locale=%s baseline lists %d keys that are now present: %s\n"+
				"drop them with: go test ./internal/i18n/ -run TestCatalogKeySetParity -update-i18n-baseline",
				locale, len(stale), summarizeKeys(stale))
		}
	}
}

// TestCatalogMessagesNonEmpty rejects blank messages. A blank entry renders as
// nothing in the UI, which reads as a missing feature rather than a missing
// translation.
func TestCatalogMessagesNonEmpty(t *testing.T) {
	locales := append([]string{LocaleEN}, parityLocales...)
	for _, locale := range locales {
		var blank []string
		for key, msg := range catalogs[locale] {
			if strings.TrimSpace(msg) == "" {
				blank = append(blank, key)
			}
		}
		sort.Strings(blank)
		if len(blank) > 0 {
			t.Errorf("locale=%s has %d blank messages: %s", locale, len(blank), summarizeKeys(blank))
		}
	}
}

func readParityBaseline(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(parityBaselinePath))
	if err != nil {
		t.Fatalf("read %s: %v (create it with -update-i18n-baseline)", parityBaselinePath, err)
	}
	baseline := map[string][]string{}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("parse %s: %v", parityBaselinePath, err)
	}
	return baseline
}

func writeParityBaseline(t *testing.T, current map[string][]string) {
	t.Helper()
	// Locales without gaps are omitted so the file only records real debt.
	baseline := map[string][]string{}
	for locale, keys := range current {
		if len(keys) > 0 {
			baseline[locale] = keys
		}
	}
	raw, err := json.MarshalIndent(baseline, "", "  ")
	if err != nil {
		t.Fatalf("marshal baseline: %v", err)
	}
	raw = append(raw, '\n')
	path := filepath.FromSlash(parityBaselinePath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create testdata dir: %v", err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	t.Logf("wrote %s", parityBaselinePath)
}

// summarizeKeys keeps failure output readable when many keys are wrong.
func summarizeKeys(keys []string) string {
	const limit = 12
	if len(keys) <= limit {
		return strings.Join(keys, ", ")
	}
	return strings.Join(keys[:limit], ", ") + ", ..."
}
