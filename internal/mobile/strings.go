package mobile

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/egoist/mygo/i18n"
)

//go:embed strings.json
var stringsJSON []byte

// messages holds the texts the shared catalogs lack, by language and key.
var messages = func() map[string]map[string]string {
	var tree map[string]map[string]any
	if err := json.Unmarshal(stringsJSON, &tree); err != nil {
		panic(err)
	}
	all := make(map[string]map[string]string, len(tree))
	for locale, texts := range tree {
		all[locale] = map[string]string{}
		flatten(all[locale], "", texts)
	}
	return all
}()

func flatten(into map[string]string, prefix string, texts map[string]any) {
	for key, value := range texts {
		switch value := value.(type) {
		case string:
			into[prefix+key] = value
		case map[string]any:
			flatten(into, prefix+key+".", value)
		}
	}
}

func message(locale, key string) string {
	if text, ok := messages[locale][key]; ok {
		return text
	}
	return messages["en"][key]
}

// stemCount says how many stems a song has, in the plural form of locale.
func stemCount(locale string, count int) string {
	return plural(locale, "mobile.stemCount_", count)
}

func plural(locale, key string, count int) string {
	n, err := i18n.NewOperands(count)
	if err != nil {
		return ""
	}
	if _, ok := messages[locale]; !ok {
		locale = "en"
	}
	text, ok := messages[locale][key+i18n.PluralCategory(locale, n).String()]
	if !ok {
		text = message(locale, key+"other")
	}
	return strings.ReplaceAll(text, "{{count}}", strconv.Itoa(count))
}

// text returns the text of key in the app's language, and follows it.
func (a *App) text(key string) string {
	locale := a.store.Locale.Get()
	if strings.HasPrefix(key, "mobile.") {
		return message(locale, key)
	}
	return a.store.T(key)
}

func (a *App) label(key string) func() string { return func() string { return a.text(key) } }

// sentence joins what a screen reader says about one thing.
func (a *App) sentence(parts ...string) string {
	comma := ", "
	switch locale := a.store.Locale.Get(); {
	case strings.HasPrefix(locale, "zh"):
		comma = "，"
	case locale == "ja":
		comma = "、"
	}
	return strings.Join(parts, comma)
}

func replaceTitle(text, title string) string { return strings.ReplaceAll(text, "{{title}}", title) }

func fill(text string, pairs ...string) string {
	for i := 0; i+1 < len(pairs); i += 2 {
		text = strings.ReplaceAll(text, pairs[i], pairs[i+1])
	}
	return text
}
