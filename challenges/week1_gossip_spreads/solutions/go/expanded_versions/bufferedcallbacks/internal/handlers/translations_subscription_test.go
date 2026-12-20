package handlers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTranslatorNormalizesCaseAndPunctuation(t *testing.T) {
	sub := TranslationSubscription{
		Topic: Spanish,
		Translations: []Translation{
			{
				SourceLanguage: Italian,
				Phrases: map[string]string{
					"¿Cómo estás?":   "¿Cómo estás?",
					"you're welcome": "De nada",
				},
			},
			{
				SourceLanguage: English,
				Phrases: map[string]string{
					"i dont understand": "No entiendo",
					"good bye":          "Adiós",
					"hello":             "Hola",
					"goodbye goodbye":   "Adiós Adiós",
				},
			},
		},
	}
	translator := NewTranslator(sub)

	tests := []struct {
		source  Language
		content string
		want    string
	}{
		{Italian, "  ¿cómo estás!", "¿Cómo estás?"},
		{Italian, "YOU'RE WELCOME.", "De nada"},
		{English, "I don't understand", "No entiendo"},
		{English, "GOOD BYE", "Adiós"},
		{English, "Hello", "Hola"},
		{English, "Goodbye Goodbye", "Adiós Adiós"},
	}
	for _, test := range tests {
		got, ok := translator.Translate(test.source, test.content)
		if !ok {
			t.Errorf("Translate(%q) not found", test.content)
			continue
		}
		if got != test.want {
			t.Errorf("Translate(%q) = %q, want %q", test.content, got, test.want)
		}
	}

	if _, ok := translator.Translate(Latin, "hi"); ok {
		t.Error("unexpected translation for missing source language")
	}
}

func TestLoadTranslationSubscription(t *testing.T) {
	path := filepath.Join(t.TempDir(), "translation.json")
	content := `{"topic":"french","translations":[{"source":"english","phrases":{"hi":"Bonjour"}}]}`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	sub, err := LoadTranslationSubscription(path)
	if err != nil {
		t.Fatalf("LoadTranslationSubscription returned error: %v", err)
	}
	if sub.Topic != French {
		t.Fatalf("topic = %s, want french", sub.Topic)
	}
	sources := sub.SourceLanguages()
	if len(sources) != 1 || sources[0] != English {
		t.Fatalf("sources = %v, want [english]", sources)
	}
}
