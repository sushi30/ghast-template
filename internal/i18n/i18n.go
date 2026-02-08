package i18n

import (
	"embed"
	"fmt"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.toml
var localesFS embed.FS

// I18nInterface defines the methods that an i18n service should implement.
type I18nInterface interface {
	T(lang, key string, data ...map[string]interface{}) string
}

// I18n manages the internationalization bundle and localizers.
type I18n struct {
	bundle     *i18n.Bundle
	localizers map[string]*i18n.Localizer
}

// New creates a new I18n instance with loaded translations.
func New() (*I18n, error) {
	bundle := i18n.NewBundle(language.Hebrew)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	// Load Hebrew translations
	heData, err := localesFS.ReadFile("locales/he.toml")
	if err != nil {
		return nil, fmt.Errorf("failed to read he.toml: %w", err)
	}
	if _, err := bundle.ParseMessageFileBytes(heData, "he.toml"); err != nil {
		return nil, fmt.Errorf("failed to parse he.toml: %w", err)
	}

	// Load English translations
	enData, err := localesFS.ReadFile("locales/en.toml")
	if err != nil {
		return nil, fmt.Errorf("failed to read en.toml: %w", err)
	}
	if _, err := bundle.ParseMessageFileBytes(enData, "en.toml"); err != nil {
		return nil, fmt.Errorf("failed to parse en.toml: %w", err)
	}

	// Create localizers
	localizers := map[string]*i18n.Localizer{
		"he": i18n.NewLocalizer(bundle, "he"),
		"en": i18n.NewLocalizer(bundle, "en"),
	}

	return &I18n{
		bundle:     bundle,
		localizers: localizers,
	}, nil
}

// T translates a message key to the given language.
// If data is provided, it will be used for template interpolation.
// Returns the key itself if the translation is missing.
func (i *I18n) T(lang, key string, data ...map[string]interface{}) string {
	localizer := i.GetLocalizer(lang)
	if localizer == nil {
		return key
	}

	config := &i18n.LocalizeConfig{
		MessageID: key,
	}

	if len(data) > 0 && data[0] != nil {
		config.TemplateData = data[0]
	}

	result, err := localizer.Localize(config)
	if err != nil {
		// Return key as fallback
		return key
	}

	return result
}

// GetLocalizer returns a localizer for the given language.
// Defaults to Hebrew if the language is not valid.
func (i *I18n) GetLocalizer(lang string) *i18n.Localizer {
	if localizer, ok := i.localizers[lang]; ok {
		return localizer
	}
	// Default to Hebrew
	return i.localizers["he"]
}
