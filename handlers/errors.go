package handlers

import (
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
)

func redactProviderToken(message string) string {
	for _, variable := range []string{"OPENROUTER_API_KEY"} {
		if token := strings.TrimSpace(os.Getenv(variable)); token != "" {
			message = strings.ReplaceAll(message, token, "[redacted]")
		}
	}
	return message
}

func parseJobID(w http.ResponseWriter, r *http.Request) (string, bool) {
	parsed, err := uuid.Parse(r.PathValue("job_id"))
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return "", false
	}
	return parsed.String(), true
}
