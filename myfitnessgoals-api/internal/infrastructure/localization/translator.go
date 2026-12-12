package localization

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"
)

var (
	translations map[string]map[string]string
	once         sync.Once
	mu           sync.RWMutex
	defaultLang  = "en"
	initErr      error
)

//go:embed translations.json
var translationsFS embed.FS

func Translate(lang, key string) string {
	mu.RLock()
	defer mu.RUnlock()

	// Gracefully handle uninitialized translations
	if translations == nil {
		return key
	}

	if messages, exists := translations[lang]; exists {
		if msg, exists := messages[key]; exists {
			return msg
		}
	}

	if lang == defaultLang {
		return key
	}

	// Fallback to default language
	if messages, exists := translations[defaultLang]; exists {
		if msg, exists := messages[key]; exists {
			return msg
		}
	}

	return key
}

func InitTranslations() error {
	once.Do(func() {
		file, err := translationsFS.ReadFile("translations.json")
		if err != nil {
			initErr = fmt.Errorf("failed to read translations.json: %w", err)
			return
		}

		err = json.Unmarshal(file, &translations)
		if err != nil {
			initErr = fmt.Errorf("failed to unmarshal translations.json: %w", err)
			return
		}

		if translations == nil {
			initErr = fmt.Errorf("translations map is nil after unmarshal")
			return
		}
	})

	return initErr
}
