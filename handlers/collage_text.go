package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/vansh-mak/tvily/ai"
	"github.com/vansh-mak/tvily/renderer"
)

func CollageTextHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		LayoutID string `json:"layout_id"`
		Context  string `json:"context"`
		Style    string `json:"style"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 20000)
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	catalog, err := renderer.LoadTemplateCatalog("templates/templates.json")
	if err != nil {
		http.Error(w, "Could not load layouts", http.StatusInternalServerError)
		return
	}
	layout, err := renderer.TemplateDefinition(catalog, request.LayoutID)
	if err != nil {
		http.Error(w, "Unknown layout", http.StatusBadRequest)
		return
	}
	texts, err := ai.GenerateCollageText(request.Context, request.Style, layout.TextLayers)
	if err != nil {
		log.Printf("Collage text generation failed: %s", redactProviderToken(err.Error()))
		http.Error(w, "Could not generate text. Check your context and text model configuration, then try again.", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(texts)
}
