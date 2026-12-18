package ai

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/vansh-mak/tvily/magazine"
	"github.com/vansh-mak/tvily/renderer"
)

type PageWriting struct {
	PageNumber    int    `json:"page_number"`
	Heading       string `json:"heading"`
	Text          string `json:"text"`
	MaxCharacters int    `json:"max_characters"`
}

type WritingPageContext struct {
	PageNumber     int    `json:"page_number"`
	LayoutID       string `json:"layout_id"`
	LayoutName     string `json:"layout_name"`
	PhotoCount     int    `json:"photo_count"`
	CanvasWidth    int    `json:"canvas_width"`
	CanvasHeight   int    `json:"canvas_height"`
	TextAreaX      int    `json:"text_area_x"`
	TextAreaY      int    `json:"text_area_y"`
	TextAreaWidth  int    `json:"text_area_width"`
	TextAreaHeight int    `json:"text_area_height"`
	MaxCharacters  int    `json:"max_characters"`
}

func BuildWritingPageContexts(plan magazine.Plan, catalog renderer.TemplateCatalog) ([]WritingPageContext, error) {
	contexts := make([]WritingPageContext, 0, len(plan.Pages))
	for _, page := range plan.Pages {
		info, err := catalog.GetTemplate(page.LayoutID)
		if err != nil {
			return nil, err
		}
		template, err := renderer.TemplateDefinition(catalog, page.LayoutID)
		if err != nil {
			return nil, err
		}
		area := renderer.TemplateTextArea(template)
		limit := renderer.TextCharacterLimit(area)
		if limit < 1 {
			return nil, fmt.Errorf("layout %q does not leave enough room for page copy", page.LayoutID)
		}
		contexts = append(contexts, WritingPageContext{
			PageNumber: page.PageNumber, LayoutID: page.LayoutID, LayoutName: info.Name,
			PhotoCount: len(page.PhotoIDs), CanvasWidth: template.Canvas.Width, CanvasHeight: template.Canvas.Height,
			TextAreaX: area.X, TextAreaY: area.Y, TextAreaWidth: area.Width, TextAreaHeight: area.Height,
			MaxCharacters: limit,
		})
	}
	return contexts, nil
}

func GeneratePageWriting(tripContext, style string, pages []WritingPageContext) ([]PageWriting, error) {
	tripContext = strings.TrimSpace(tripContext)
	if tripContext == "" {
		return nil, fmt.Errorf("trip context is required")
	}
	if utf8.RuneCountInString(tripContext) > 3000 {
		return nil, fmt.Errorf("trip context must be 3000 characters or fewer")
	}
	style = strings.ToLower(strings.TrimSpace(style))
	switch style {
	case "poem", "prose", "quote":
	default:
		return nil, fmt.Errorf("writing style must be poem, prose, or quote")
	}
	if len(pages) < 1 || len(pages) > 20 {
		return nil, fmt.Errorf("writing must cover between 1 and 20 pages")
	}
	model := strings.TrimSpace(os.Getenv("OPENROUTER_TEXT_MODEL"))
	if model == "" {
		return nil, fmt.Errorf("OPENROUTER_TEXT_MODEL is not set")
	}
	pageJSON, err := json.Marshal(pages)
	if err != nil {
		return nil, fmt.Errorf("encode page layout details: %w", err)
	}
	systemPrompt := `Write page copy for a travel photo magazine using only the trip context supplied by the user. Do not analyze or claim to see the photos. The selected layout metadata includes each page's reserved text area and character limit; stay within that limit so the copy fits. Keep headings to 60 characters or fewer so they fit on one line. Produce distinct, page-specific writing for every page in order. Return JSON only in this shape: {"pages":[{"page_number":1,"heading":"short optional heading","text":"page copy"}]}. Do not include markdown fences or commentary. Never invent specific events, locations, people, or quotes attributed to real people.`
	styleInstruction := map[string]string{
		"poem":  "Write a compact original poem, 2 to 4 short lines, matching the available space.",
		"prose": "Write 1 to 2 concise, warm prose sentences matching the available space.",
		"quote": "Write one original, simple quote-like line. Do not attribute it to a real person.",
	}[style]
	userPayload, err := json.Marshal(struct {
		TripContext string          `json:"trip_context"`
		Style       string          `json:"writing_style"`
		Instruction string          `json:"style_instruction"`
		Pages       json.RawMessage `json:"pages"`
	}{tripContext, style, styleInstruction, pageJSON})
	if err != nil {
		return nil, fmt.Errorf("encode page writing request: %w", err)
	}
	// Reasoning-capable models may use part of the completion budget before
	// returning the visible JSON, so reserve substantially more output space.
	maxTokens := min(16000, max(4000, len(pages)*1000))
	output, err := callOpenRouterText(model, []chatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: string(userPayload)},
	}, maxTokens)
	if err != nil {
		return nil, fmt.Errorf("generate page writing: %w", err)
	}
	var result struct {
		Pages []PageWriting `json:"pages"`
	}
	if err := decodeModelJSON(output, &result); err != nil {
		return nil, fmt.Errorf("parse page writing JSON: %w", err)
	}
	if err := ValidatePageWriting(result.Pages, pages); err != nil {
		return nil, err
	}
	for index := range result.Pages {
		result.Pages[index].MaxCharacters = pages[index].MaxCharacters
	}
	return result.Pages, nil
}

func ValidatePageWriting(writing []PageWriting, layouts []WritingPageContext) error {
	if len(writing) != len(layouts) {
		return fmt.Errorf("writing contains %d pages; expected %d", len(writing), len(layouts))
	}
	for index, page := range writing {
		if page.PageNumber != layouts[index].PageNumber {
			return fmt.Errorf("writing contains an invalid page number %d", page.PageNumber)
		}
		if strings.TrimSpace(page.Text) == "" {
			return fmt.Errorf("writing for page %d is empty", page.PageNumber)
		}
		textLength := utf8.RuneCountInString(strings.TrimSpace(page.Text))
		if textLength > layouts[index].MaxCharacters {
			return fmt.Errorf("writing for page %d exceeds its %d-character text area (%d characters)", page.PageNumber, layouts[index].MaxCharacters, textLength)
		}
		if utf8.RuneCountInString(strings.TrimSpace(page.Heading)) > 60 {
			return fmt.Errorf("heading for page %d exceeds 60 characters", page.PageNumber)
		}
	}
	return nil
}
