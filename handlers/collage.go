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
		LayoutID              string            `json:"layout_id"`
		BackgroundDescription string            `json:"background_description"`
		Title                 string            `json:"title"`
		Font                  string            `json:"font"`
		TextColor             string            `json:"text_color"`
		TitleSize             int               `json:"title_size"`
		TitlePosition         string            `json:"title_position"`
		TitleAlign            string            `json:"title_align"`
		TextOverrides         map[string]string `json:"text_overrides"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.LayoutID == "" {
		http.Error(w, "Choose a layout", http.StatusBadRequest)
		return
	}
	request.BackgroundDescription = strings.TrimSpace(request.BackgroundDescription)
	request.Title = strings.TrimSpace(request.Title)
	if request.TitleSize == 0 {
		request.TitleSize = 56
	}
	if request.TitlePosition == "" {
		request.TitlePosition = "top"
	}
	if request.TitleAlign == "" {
		request.TitleAlign = "center"
	}
	if request.TitleSize < 24 || request.TitleSize > 120 ||
		(request.TitlePosition != "top" && request.TitlePosition != "middle" && request.TitlePosition != "bottom") ||
		(request.TitleAlign != "left" && request.TitleAlign != "center" && request.TitleAlign != "right") {
		http.Error(w, "Choose a valid title size, position and alignment", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(request.Title) > 60 || !validTitleStyle(request.Font, request.TextColor) {
		http.Error(w, "Use a title of up to 60 characters and a supported text style", http.StatusBadRequest)
		return
	}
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
	definition, err := renderer.TemplateDefinition(catalog, request.LayoutID)
	if err != nil {
		http.Error(w, "Could not load layout", http.StatusInternalServerError)
		return
	}
	knownLayers := make(map[string]renderer.TextLayer, len(definition.TextLayers))
	for _, layer := range definition.TextLayers {
		knownLayers[layer.ID] = layer
	}
	for id, value := range request.TextOverrides {
		layer, exists := knownLayers[id]
		limit := layer.MaxCharacters
		if limit == 0 {
			limit = 150
		}
		if !exists || utf8.RuneCountInString(strings.TrimSpace(value)) > limit ||
			(layer.Kind == "heading" && len(strings.Fields(value)) > 2) {
			http.Error(w, "Invalid layout text", http.StatusBadRequest)
			return
		}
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
	var layers []renderer.TextLayer
	if request.Title != "" {
		margin := min(60, definition.Canvas.Width/10)
		height := min(definition.Canvas.Height-2*margin, request.TitleSize*2)
		y := margin
		switch request.TitlePosition {
		case "middle":
			y = (definition.Canvas.Height - height) / 2
		case "bottom":
			y = definition.Canvas.Height - margin - height
		}
		layers = append(layers, renderer.TextLayer{ID: "user_title", Text: request.Title, X: margin, Y: y, Width: definition.Canvas.Width - 2*margin, Height: height, Font: request.Font, Size: request.TitleSize, Color: request.TextColor, Align: request.TitleAlign})
	}
	if err := renderer.RenderCollage(catalog, request.LayoutID, photos, output, layers, request.TextOverrides, background...); err != nil {
		http.Error(w, "Could not render the collage", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, output)
}

func validTitleStyle(font, ink string) bool {
	if font != "" && font != "regular" && font != "bold" && font != "italic" && font != "mono" {
		return false
	}
	if ink == "" {
		return true
	}
	if len(ink) != 7 || ink[0] != '#' {
		return false
	}
	for _, c := range ink[1:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}
