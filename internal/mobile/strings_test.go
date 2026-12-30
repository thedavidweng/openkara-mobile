package mobile

import (
	"maps"
	"slices"
	"strings"
	"testing"

	mygoi18n "github.com/egoist/mygo/i18n"

	"github.com/thedavidweng/openkara/internal/i18n"
)

const stemKey = "mobile.stemCount_"

var pluralKeys = []string{
	stemKey,
	"mobile.import.done_",
	"mobile.import.songCount_",
	"mobile.import.skipped_",
	"mobile.import.duplicates_",
}

func pluralKey(key string) string {
	for _, prefix := range pluralKeys {
		if strings.HasPrefix(key, prefix) {
			return prefix
		}
	}
	return ""
}

func plain(texts map[string]string) []string {
	var keys []string
	for key, text := range texts {
		if text != "" && pluralKey(key) == "" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

func TestEveryLanguageHasEveryText(t *testing.T) {
	want := plain(messages["en"])
	locales := i18n.Must("en").SupportedLocales()
	if len(locales) != len(messages) {
		t.Errorf("%d languages, the shared texts have %d", len(messages), len(locales))
	}
	for _, locale := range locales {
		texts := messages[locale.Code]
		if got := plain(texts); !slices.Equal(got, want) {
			t.Errorf("%s has %v, want %v", locale.Code, got, want)
		}
		if !strings.Contains(texts["mobile.addToQueue"], "{{title}}") {
			t.Errorf("%s adds no title: %q", locale.Code, texts["mobile.addToQueue"])
		}
		if !strings.Contains(texts["mobile.unsupportedPlaybackFormat"], "{{format}}") {
			t.Errorf("%s playback format has no {{format}}: %q", locale.Code, texts["mobile.unsupportedPlaybackFormat"])
		}
		for _, prefix := range pluralKeys {
			var forms []string
			for _, category := range mygoi18n.PluralCategories(locale.Code) {
				forms = append(forms, prefix+category.String())
			}
			slices.Sort(forms)
			var have []string
			for key := range maps.Keys(texts) {
				if strings.HasPrefix(key, prefix) {
					have = append(have, key)
				}
			}
			slices.Sort(have)
			if !slices.Equal(have, forms) {
				t.Errorf("%s has the plurals %v, want %v", locale.Code, have, forms)
			}
		}
	}
}

func TestStemCount(t *testing.T) {
	for _, test := range []struct {
		locale string
		count  int
		want   string
	}{
		{"en", 1, "1 stem"},
		{"en", 4, "4 stems"},
		{"zh-CN", 4, "4 条音轨"},
		{"xx", 2, "2 stems"},
		{"ru", 2, strings.ReplaceAll(messages["ru"][stemKey+"few"], "{{count}}", "2")},
		{"ru", 5, strings.ReplaceAll(messages["ru"][stemKey+"many"], "{{count}}", "5")},
	} {
		if got := stemCount(test.locale, test.count); got != test.want {
			t.Errorf("stemCount(%q, %d) = %q, want %q", test.locale, test.count, got, test.want)
		}
	}
}

func TestMissingTextsFallBackToEnglish(t *testing.T) {
	if got := message("xx", "mobile.noResults"); got != "No songs found" {
		t.Errorf("unknown language says %q", got)
	}
	if got := message("de", "mobile.search"); got != "Titel oder Interpret" {
		t.Errorf("German says %q", got)
	}
}
