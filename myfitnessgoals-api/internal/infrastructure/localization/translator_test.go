package localization

import "testing"

func TestInitTranslationsLoadsEmbeddedFile(t *testing.T) {
	if err := InitTranslations(); err != nil {
		t.Fatalf("InitTranslations() returned error: %v", err)
	}
	// Idempotent: a second call must not error or reload.
	if err := InitTranslations(); err != nil {
		t.Fatalf("InitTranslations() second call returned error: %v", err)
	}

	mu.RLock()
	defer mu.RUnlock()
	if len(translations["en"]) == 0 {
		t.Error("expected non-empty \"en\" translations after init")
	}
	if len(translations["hr"]) == 0 {
		t.Error("expected non-empty \"hr\" translations after init")
	}
}

func TestTranslate(t *testing.T) {
	// Swap in a controlled set so assertions don't depend on file contents.
	mu.Lock()
	orig := translations
	translations = map[string]map[string]string{
		"en": {"greeting": "Hello", "en_only": "English only"},
		"hr": {"greeting": "Bok"},
	}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		translations = orig
		mu.Unlock()
	})

	tests := []struct {
		name, lang, key, want string
	}{
		{"existing en", "en", "greeting", "Hello"},
		{"existing hr", "hr", "greeting", "Bok"},
		{"missing in hr falls back to en", "hr", "en_only", "English only"},
		{"unknown language falls back to en", "de", "greeting", "Hello"},
		{"missing key in default returns key verbatim", "en", "nope", "nope"},
		{"missing key everywhere returns key verbatim", "hr", "nope", "nope"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Translate(tt.lang, tt.key); got != tt.want {
				t.Errorf("Translate(%q, %q) = %q, want %q", tt.lang, tt.key, got, tt.want)
			}
		})
	}
}

func TestTranslateUninitializedReturnsKey(t *testing.T) {
	mu.Lock()
	orig := translations
	translations = nil
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		translations = orig
		mu.Unlock()
	})

	if got := Translate("en", "any_key"); got != "any_key" {
		t.Errorf("Translate with nil translations = %q, want %q", got, "any_key")
	}
}
