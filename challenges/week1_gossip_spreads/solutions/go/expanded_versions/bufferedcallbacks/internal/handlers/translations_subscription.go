package handlers

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"
)

type Language string

const (
	English    Language = "english"
	Spanish    Language = "spanish"
	French     Language = "french"
	Italian    Language = "italian"
	Portuguese Language = "portuguese"
	Latin      Language = "latin"
	Romanian   Language = "romanian"
	Dutch      Language = "dutch"
)

func (l Language) String() string {
	return string(l)
}

type TranslationSubscription struct {
	Topic        Language      `json:"topic"`
	Translations []Translation `json:"translations"`
}

type Translation struct {
	SourceLanguage Language          `json:"source"`
	Phrases        map[string]string `json:"phrases"`
}

func LoadTranslationSubscription(path string) (TranslationSubscription, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TranslationSubscription{}, fmt.Errorf("read config %s: %w", path, err)
	}

	var sub TranslationSubscription
	if err := json.Unmarshal(data, &sub); err != nil {
		return TranslationSubscription{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if sub.Topic == "" {
		return TranslationSubscription{}, fmt.Errorf("config %s has no topic", path)
	}
	if len(sub.Translations) == 0 {
		return TranslationSubscription{}, fmt.Errorf("config %s has no translations", path)
	}
	return sub, nil
}

func (s TranslationSubscription) SourceLanguages() []Language {
	seen := make(map[Language]struct{})
	sources := make([]Language, 0, len(s.Translations))
	for _, translation := range s.Translations {
		if translation.SourceLanguage == "" {
			continue
		}
		if _, ok := seen[translation.SourceLanguage]; ok {
			continue
		}
		seen[translation.SourceLanguage] = struct{}{}
		sources = append(sources, translation.SourceLanguage)
	}
	return sources
}

type Translator struct {
	entries map[Language]map[string]string
}

func NewTranslator(sub TranslationSubscription) *Translator {
	entries := make(map[Language]map[string]string, len(sub.Translations))
	for _, translation := range sub.Translations {
		phrases := make(map[string]string, len(translation.Phrases))
		for key, value := range translation.Phrases {
			phrases[normalizePhrase(key)] = value
		}
		entries[translation.SourceLanguage] = phrases
	}
	return &Translator{entries: entries}
}

func (t *Translator) Translate(source Language, content string) (string, bool) {
	if t == nil {
		return "", false
	}
	phrases, ok := t.entries[source]
	if !ok {
		return "", false
	}
	translation, ok := phrases[normalizePhrase(content)]
	return translation, ok
}

func normalizePhrase(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, value)
}
