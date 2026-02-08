package i18n

import (
	"context"
	"log"
	"net/http"
)

type contextKey string

const (
	languageKey  contextKey = "language"
	directionKey contextKey = "direction"
)

// LanguageMiddleware detects the language from the request and sets it in the context.
// It prioritizes: 1. cookie "lang", 2. default "he". The "lang" query parameter is deprecated and will be ignored.
func LanguageMiddleware(i18n *I18n) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var lang string
			cookieMaxAge := 365 * 24 * 60 * 60 // 1 year

			// 1. Check for "lang" query parameter
			if queryLang := r.URL.Query().Get("lang"); queryLang != "" {
				if isValidLang(queryLang) {
					lang = queryLang
					http.SetCookie(w, &http.Cookie{
						Name:   "lang",
						Value:  lang,
						Path:   "/",
						MaxAge: cookieMaxAge,
					})
				} else {
					log.Printf("Warning: Invalid 'lang' query parameter value '%s'. It will be ignored.", queryLang)
				}
			}

			// 2. Check for language in cookie if not set by query param
			if lang == "" {
				if cookie, err := r.Cookie("lang"); err == nil && isValidLang(cookie.Value) {
					lang = cookie.Value
				}
			}

			// 3. Default language if not found
			if lang == "" {
				lang = "he" // Default language
				// Set default language in cookie for persistence
				http.SetCookie(w, &http.Cookie{
					Name:   "lang",
					Value:  lang,
					Path:   "/",
					MaxAge: cookieMaxAge,
				})
			}

			dir := GetDirection(lang)

			ctx := context.WithValue(r.Context(), languageKey, lang)
			ctx = context.WithValue(ctx, directionKey, dir)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetLanguage retrieves the language from the context.
func GetLanguage(ctx context.Context) string {
	if lang, ok := ctx.Value(languageKey).(string); ok {
		return lang
	}
	return "he" // Default language
}

// GetDirection returns the text direction for a given language.
func GetDirection(lang string) string {
	switch lang {
	case "he":
		return "rtl"
	default:
		return "ltr"
	}
}

// isValidLang checks if the language is supported.
func isValidLang(lang string) bool {
	return lang == "he" || lang == "en"
}
