package ai

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/vansh-mak/tvily/renderer"
)

func GenerateCollageText(contextText, style string, layers []renderer.TextLayer) (map[string]string, error) {
	contextText = strings.TrimSpace(contextText)
	if contextText == "" || utf8.RuneCountInString(contextText) > 3000 {
		return nil, fmt.Errorf("provide context of up to 3000 characters")
	}
	if style != "prose" && style != "poem" && style != "quote" {
		return nil, fmt.Errorf("invalid writing style")
	}
	if len(layers) == 0 {
		return nil, fmt.Errorf("layout has no text areas")
	}
	type area struct {
		ID    string `json:"id"`
		Kind  string `json:"kind"`
		Limit int    `json:"max_characters"`
	}
	areas := make([]area, 0, len(layers))
	for _, layer := range layers {
		limit := layer.MaxCharacters
		if limit <= 0 {
			limit = 150
		}
		areas = append(areas, area{layer.ID, layer.Kind, limit})
	}
	payload, err := json.Marshal(struct {
		Context string `json:"context"`
		Style   string `json:"style"`
		Areas   []area `json:"areas"`
	}{contextText, style, areas})
	if err != nil {
		return nil, err
	}
	output, err := callOpenRouterText(strings.TrimSpace(os.Getenv("OPENROUTER_TEXT_MODEL")), []chatMessage{
		{Role: "system", Content: `Write text for a photo collage using only the supplied context. For heading areas use 1 or 2 words. For other areas use the requested style (prose, poem, or original quote). Keep each text within its max_characters, counting spaces. Do not invent facts or attribute quotes. Return JSON only as {"texts":{"area_id":"text"}} using exactly the provided IDs.`},
		{Role: "user", Content: string(payload)},
	}, 4000)
	if err != nil {
		return nil, err
	}
	var result struct {
		Texts map[string]string `json:"texts"`
	}
	if err := decodeModelJSON(output, &result); err != nil {
		return nil, fmt.Errorf("parse collage text: %w", err)
	}
	if len(result.Texts) != len(areas) {
		return nil, fmt.Errorf("model returned an incorrect number of text areas")
	}
	for _, a := range areas {
		value := strings.TrimSpace(result.Texts[a.ID])
		if value == "" || utf8.RuneCountInString(value) > a.Limit || (a.Kind == "heading" && len(strings.Fields(value)) > 2) {
			return nil, fmt.Errorf("model returned invalid text for area %s", a.ID)
		}
		result.Texts[a.ID] = value
	}
	return result.Texts, nil
}
