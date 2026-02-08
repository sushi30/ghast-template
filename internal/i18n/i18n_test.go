package i18n

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	i18n, err := New()
	assert.NoError(t, err)
	assert.NotNil(t, i18n)
	assert.NotNil(t, i18n.bundle)
	assert.Len(t, i18n.localizers, 2)
	assert.NotNil(t, i18n.localizers["he"])
	assert.NotNil(t, i18n.localizers["en"])
}

func TestT(t *testing.T) {
	i18n, _ := New()

	// Test valid key
	assert.Equal(t, "התחברות", i18n.T("he", "auth.login"))
	assert.Equal(t, "Login", i18n.T("en", "auth.login"))

	// Test invalid key
	assert.Equal(t, "invalid.key", i18n.T("he", "invalid.key"))

	// Test fallback to default language
	assert.Equal(t, "התחברות", i18n.T("fr", "auth.login"))

	// Test with template data
	assert.Equal(t, "Welcome, TestUser", i18n.T("en", "dashboard.welcome", map[string]interface{}{"Name": "TestUser"}))
}

func TestGetDirection(t *testing.T) {
	assert.Equal(t, "rtl", GetDirection("he"))
	assert.Equal(t, "ltr", GetDirection("en"))
	assert.Equal(t, "ltr", GetDirection("fr"))
}

func TestLanguageMiddleware(t *testing.T) {
	i18n, _ := New()
	mw := LanguageMiddleware(i18n)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := GetLanguage(r.Context())
		dir := GetDirection(lang)
		w.Write([]byte(lang + ":" + dir))
	})

	// Test with query param
	req := httptest.NewRequest("GET", "/?lang=en", nil)
	rr := httptest.NewRecorder()
	mw(handler).ServeHTTP(rr, req)
	assert.Equal(t, "en:ltr", rr.Body.String())

	// Test with default
	req = httptest.NewRequest("GET", "/", nil)
	rr = httptest.NewRecorder()
	mw(handler).ServeHTTP(rr, req)
	assert.Equal(t, "he:rtl", rr.Body.String())
}

func TestFormatDate(t *testing.T) {
	tm := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, "02/01/2024", FormatDate(tm, "he"))
	assert.Equal(t, "01/02/2024", FormatDate(tm, "en"))
}

func TestFormatTime(t *testing.T) {
	tm := time.Date(2024, 1, 2, 15, 4, 0, 0, time.UTC)
	assert.Equal(t, "15:04", FormatTime(tm))
}

func TestFormatDayName(t *testing.T) {
	tm := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC) // Tuesday
	assert.Equal(t, "יום שלישי", FormatDayName(tm, "he"))
	assert.Equal(t, "Tuesday", FormatDayName(tm, "en"))
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Now()
	assert.Equal(t, "just now", FormatRelativeTime(now, "en"))
	assert.Equal(t, "זה עתה", FormatRelativeTime(now, "he"))

	fiveMinutesAgo := now.Add(-5 * time.Minute)
	assert.Equal(t, "5 minutes ago", FormatRelativeTime(fiveMinutesAgo, "en"))
	assert.Equal(t, "לפני 5 דקות", FormatRelativeTime(fiveMinutesAgo, "he"))
}
