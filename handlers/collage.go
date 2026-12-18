package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/vansh-mak/tvily/ai"
	"github.com/vansh-mak/tvily/renderer"
)

// CollageHandler renders an uploaded set of photos directly into a chosen layout.
func CollageHandler(w http.ResponseWriter, r *http.Request) {
	jobID, ok := parseJobID(w, r)
	if !ok {
		return
	}
	var request struct {
		LayoutID              string `json:"layout_id"`
		BackgroundDescription string `json:"background_description"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.LayoutID == "" {
		http.Error(w, "Choose a layout", http.StatusBadRequest)
		return
	}
	request.BackgroundDescription = strings.TrimSpace(request.BackgroundDescription)
	if utf8.RuneCountInString(request.BackgroundDescription) > 1000 {
		http.Error(w, "Background description must be 1,000 characters or fewer", http.StatusBadRequest)
		return
	}
	catalog, err := renderer.LoadTemplateCatalog("templates/templates.json")
	if err != nil {
		http.Error(w, "Could not load layouts", http.StatusInternalServerError)
		return
	}
	count, err := renderer.TemplatePhotoCount(catalog, request.LayoutID)
	if err != nil || count < 2 || count > 6 {
		http.Error(w, "Unknown or unsupported layout", http.StatusBadRequest)
		return
	}
	dir := filepath.Join("temp", jobID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}
	var photos []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "photo_") {
			photos = append(photos, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(photos)
	if len(photos) != count {
		http.Error(w, "Photo count does not match the selected layout", http.StatusBadRequest)
		return
	}
	output := filepath.Join(dir, "output.png")
	var background []string
	if request.BackgroundDescription != "" {
		path := filepath.Join(dir, "background_collage.png")
		if err := ai.GenerateCollageBackground(request.BackgroundDescription, path); err != nil {
			log.Printf("Collage background generation failed for job %s: %s", jobID, redactProviderToken(err.Error()))
			http.Error(w, "Could not generate the background. Check the image model configuration and provider credits, then try again.", http.StatusBadGateway)
			return
		}
		background = append(background, path)
	}
	if err := renderer.RenderTemplateAuto(catalog, request.LayoutID, photos, output, background...); err != nil {
		http.Error(w, "Could not render the collage", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, output)
}
