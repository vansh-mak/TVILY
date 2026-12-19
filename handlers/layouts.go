package handlers

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/vansh-mak/tvily/renderer"
)

type layoutOption struct {
	ID         string               `json:"id"`
	Name       string               `json:"name"`
	PhotoCount int                  `json:"photo_count"`
	Canvas     renderer.Canvas      `json:"canvas"`
	Slots      []renderer.Slot      `json:"slots"`
	TextLayers []renderer.TextLayer `json:"text_layers"`
}

func LayoutsHandler(w http.ResponseWriter, r *http.Request) {
	catalog, err := renderer.LoadTemplateCatalog("templates/templates.json")
	if err != nil {
		http.Error(w, "Could not load layouts", http.StatusInternalServerError)
		return
	}
	layouts := make([]layoutOption, 0, len(catalog.Templates))
	for _, template := range catalog.Templates {
		definition, err := renderer.TemplateDefinition(catalog, template.ID)
		if err != nil {
			continue
		}
		layouts = append(layouts, layoutOption{ID: template.ID, Name: template.Name, PhotoCount: len(definition.Slots), Canvas: definition.Canvas, Slots: definition.Slots, TextLayers: definition.TextLayers})
	}
	sort.SliceStable(layouts, func(i, j int) bool {
		if layouts[i].PhotoCount == layouts[j].PhotoCount {
			return layouts[i].Name < layouts[j].Name
		}
		return layouts[i].PhotoCount < layouts[j].PhotoCount
	})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(layouts)
}
