package handlers

import (
	"database/sql"
	"net/http"

	"github.com/ghast/template/internal/i18n"
	"github.com/ghast/template/web/templates/pages"
)

// HomeHandler handles home page requests
type HomeHandler struct {
	db   *sql.DB
	i18n i18n.I18nInterface
}

// NewHomeHandler creates a new home handler
func NewHomeHandler(db *sql.DB, i18n i18n.I18nInterface) *HomeHandler {
	return &HomeHandler{
		db:   db,
		i18n: i18n,
	}
}

// Home renders the home page
func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) {
	lang := i18n.GetLanguage(r.Context())
	dir := i18n.GetDirection(lang)

	// Get a sample from the database
	var exampleName string
	row := h.db.QueryRow("SELECT name FROM examples WHERE id = 1")
	if err := row.Scan(&exampleName); err != nil {
		exampleName = "Ghast Template"
	}

	// Render the home page component
	component := pages.Home(lang, dir, exampleName)
	component.Render(r.Context(), w)
}

// HealthCheck returns a simple health check response
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}
