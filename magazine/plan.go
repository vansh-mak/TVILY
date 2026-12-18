package magazine

import (
	"fmt"
	"strings"
)

// Plan is the local page and photo assignment consumed by the renderer.
type Plan struct {
	Title string `json:"title"`
	Style string `json:"style"`
	Pages []Page `json:"pages"`
}

type Page struct {
	PageNumber          int      `json:"page_number"`
	LayoutID            string   `json:"layout_id"`
	PhotoIDs            []string `json:"photo_ids"`
	BackgroundDirection string   `json:"background_direction"`
}

// ValidatePlan ensures the local plan assigns every uploaded photo exactly
// once and uses only layouts with matching photo counts.
func ValidatePlan(plan Plan, photoIDs []string, pagePhotoCounts []int, layoutPhotoCounts map[string]int) error {
	if len(pagePhotoCounts) < 1 || len(pagePhotoCounts) > 20 {
		return fmt.Errorf("magazine plan must contain between 1 and 20 pages")
	}
	if strings.TrimSpace(plan.Title) == "" || strings.TrimSpace(plan.Style) == "" {
		return fmt.Errorf("magazine plan is missing its title or style")
	}
	if len([]rune(plan.Title)) > 120 || len([]rune(plan.Style)) > 200 {
		return fmt.Errorf("magazine plan title or style exceeds the allowed length")
	}
	if len(plan.Pages) != len(pagePhotoCounts) {
		return fmt.Errorf("magazine plan has %d pages; expected %d", len(plan.Pages), len(pagePhotoCounts))
	}
	knownPhotos := make(map[string]bool, len(photoIDs))
	for _, id := range photoIDs {
		if id == "" || knownPhotos[id] {
			return fmt.Errorf("uploaded photo IDs must be non-empty and unique")
		}
		knownPhotos[id] = true
	}
	seen := make(map[string]bool, len(photoIDs))
	for index, page := range plan.Pages {
		if pagePhotoCounts[index] < 2 || pagePhotoCounts[index] > 6 {
			return fmt.Errorf("page %d must contain between 2 and 6 photos", index+1)
		}
		if page.PageNumber != index+1 {
			return fmt.Errorf("page %d has invalid page_number %d", index+1, page.PageNumber)
		}
		if strings.TrimSpace(page.BackgroundDirection) == "" || len([]rune(page.BackgroundDirection)) > 500 {
			return fmt.Errorf("page %d has a missing or invalid background direction", index+1)
		}
		layoutPhotoCount, ok := layoutPhotoCounts[page.LayoutID]
		if !ok {
			return fmt.Errorf("page %d uses unknown layout %q", index+1, page.LayoutID)
		}
		if layoutPhotoCount != len(page.PhotoIDs) || len(page.PhotoIDs) != pagePhotoCounts[index] {
			return fmt.Errorf("page %d layout/photo count does not match its assignment", index+1)
		}
		for _, id := range page.PhotoIDs {
			if !knownPhotos[id] || seen[id] {
				return fmt.Errorf("page %d has an invalid or repeated photo ID %q", index+1, id)
			}
			seen[id] = true
		}
	}
	if len(seen) != len(photoIDs) {
		return fmt.Errorf("magazine plan does not use every uploaded photo exactly once")
	}
	return nil
}
