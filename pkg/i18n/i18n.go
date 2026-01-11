package i18n

import (
	"encoding/json"
	"os"
	"strings"
	"sync"

	"github.com/user/lazy_go/assets"
)

// Translator provides multi-language support
type Translator struct {
	mu           sync.RWMutex
	currentLang  string
	translations map[string]map[string]string
	fallbackLang string
}

var (
	defaultTranslator *Translator
	once              sync.Once
)

// init initializes the default translator
func init() {
	defaultTranslator = New()
}

// New creates a new Translator instance
func New() *Translator {
	t := &Translator{
		currentLang:  detectSystemLanguage(),
		translations: make(map[string]map[string]string),
		fallbackLang: "en",
	}
	t.loadEmbeddedTranslations()
	return t
}

// detectSystemLanguage detects the system language from environment
func detectSystemLanguage() string {
	// Check LC_ALL, LC_MESSAGES, LANG in order
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if lang := os.Getenv(env); lang != "" {
			// "tr_TR.UTF-8" -> "tr"
			lang = strings.Split(lang, "_")[0]
			lang = strings.Split(lang, ".")[0]
			if lang != "" && lang != "C" && lang != "POSIX" {
				return lang
			}
		}
	}
	return "en"
}

// loadEmbeddedTranslations loads translations from embedded filesystem
func (t *Translator) loadEmbeddedTranslations() {
	files, err := assets.Locales.ReadDir("locales")
	if err != nil {
		return
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		lang := strings.TrimSuffix(file.Name(), ".json")
		data, err := assets.Locales.ReadFile("locales/" + file.Name())
		if err != nil {
			continue
		}

		var translations map[string]string
		if err := json.Unmarshal(data, &translations); err != nil {
			continue
		}

		t.translations[lang] = translations
	}
}

// SetLanguage changes the current language
func (t *Translator) SetLanguage(lang string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.currentLang = lang
}

// GetLanguage returns the current language
func (t *Translator) GetLanguage() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.currentLang
}

// Translate translates a key to the current language
func (t *Translator) Translate(key string, args ...interface{}) string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// First, look in current language
	if trans, ok := t.translations[t.currentLang]; ok {
		if val, ok := trans[key]; ok {
			return val
		}
	}

	// Fallback to default language
	if trans, ok := t.translations[t.fallbackLang]; ok {
		if val, ok := trans[key]; ok {
			return val
		}
	}

	// If not found, return the key itself (readable fallback)
	return key
}

// AvailableLanguages returns all available languages
func (t *Translator) AvailableLanguages() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	langs := make([]string, 0, len(t.translations))
	for lang := range t.translations {
		langs = append(langs, lang)
	}
	return langs
}

// --- Global functions for convenience ---

// T translates a key (short form)
func T(key string, args ...interface{}) string {
	return defaultTranslator.Translate(key, args...)
}

// SetLanguage sets the global language
func SetLanguage(lang string) {
	defaultTranslator.SetLanguage(lang)
}

// GetLanguage returns the global language
func GetLanguage() string {
	return defaultTranslator.GetLanguage()
}

// AvailableLanguages returns all available languages
func AvailableLanguages() []string {
	return defaultTranslator.AvailableLanguages()
}
