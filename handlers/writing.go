package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/vansh-mak/tvily/ai"
	"github.com/vansh-mak/tvily/renderer"
)

type pageWritingRequest struct {
	TripContext string           `json:"trip_context"`
	Style       string           `json:"style"`
	Pages       []ai.PageWriting `json:"pages"`
}

func WritingHandler(w http.ResponseWriter, r *http.Request) {
	jobID, ok := parseJobID(w, r)
	if !ok {
		return
	}
	tempDir := filepath.Join("temp", jobID)
	preparedPath := filepath.Join(tempDir, "prepared_magazine.json")
	preparedData, err := os.ReadFile(preparedPath)
	if err != nil {
		http.Error(w, "Magazine layouts not found; select layouts first", http.StatusNotFound)
		return
	}
	var prepared preparedMagazine
	if err := json.Unmarshal(preparedData, &prepared); err != nil {
		http.Error(w, "Could not read the saved magazine layouts", http.StatusInternalServerError)
		return
	}
	var input pageWritingRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
		http.Error(w, "Invalid page writing request", http.StatusBadRequest)
		return
	}
	catalog, err := renderer.LoadTemplateCatalog("templates/templates.json")
	if err != nil {
		http.Error(w, "Could not load layouts", http.StatusInternalServerError)
		return
	}
	contexts, err := ai.BuildWritingPageContexts(prepared.Plan, catalog)
	if err != nil {
		http.Error(w, "Could not read selected layout details: "+err.Error(), http.StatusBadRequest)
		return
	}
	var pages []ai.PageWriting
	if len(input.Pages) > 0 {
		pages = input.Pages
		if err := ai.ValidatePageWriting(pages, contexts); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for index := range pages {
			pages[index].MaxCharacters = contexts[index].MaxCharacters
		}
	} else {
		tripContext := strings.TrimSpace(input.TripContext)
		if tripContext == "" {
			http.Error(w, "Enter your trip context", http.StatusBadRequest)
			return
		}
		if utf8.RuneCountInString(tripContext) > 3000 {
			http.Error(w, "Trip context must be 3000 characters or fewer", http.StatusBadRequest)
			return
		}
		pages, err = ai.GeneratePageWriting(tripContext, input.Style, contexts)
		if err != nil {
			detail := redactProviderToken(err.Error())
			log.Printf("OpenRouter page writing failed for job %s: %s", jobID, detail)
			http.Error(w, "Could not write page copy. Check OPENROUTER_API_KEY and OPENROUTER_TEXT_MODEL. Details: "+detail, http.StatusBadGateway)
			return
		}
		prepared.TripContext = tripContext
		for index := range prepared.Plan.Pages {
			prepared.Plan.Pages[index].BackgroundDirection = tripContext
		}
		encodedPlan, err := json.MarshalIndent(prepared, "", "  ")
		if err != nil {
			http.Error(w, "Could not save trip context", http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(preparedPath, encodedPlan, 0600); err != nil {
			http.Error(w, "Could not save trip context", http.StatusInternalServerError)
			return
		}
	}
	encoded, err := json.MarshalIndent(pages, "", "  ")
	if err != nil {
		http.Error(w, "Could not encode page writing", http.StatusInternalServerError)
		return
	}
	if err := os.WriteFile(filepath.Join(tempDir, "page_writing.json"), encoded, 0600); err != nil {
		http.Error(w, "Could not save page writing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		Pages []ai.PageWriting `json:"pages"`
	}{pages})
}
