package renderer

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

	"github.com/disintegration/imaging"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// TextLayer uses canvas pixels. Rotation is counterclockwise in degrees.
type TextLayer struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	MaxCharacters int     `json:"max_characters"`
	Text          string  `json:"text"`
	X             int     `json:"x"`
	Y             int     `json:"y"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	Font          string  `json:"font"`
	Size          int     `json:"size"`
	Color         string  `json:"color"`
	Align         string  `json:"align"`
	Rotation      float64 `json:"rotation"`
	LineSpacing   float64 `json:"line_spacing"`
}

func textFont(name string) ([]byte, bool) {
	switch name {
	case "regular", "":
		return goregular.TTF, true
	case "bold":
		return gobold.TTF, true
	case "italic":
		return goitalic.TTF, true
	case "mono":
		return gomono.TTF, true
	default:
		return nil, false
	}
}

// layoutText measures the same lines and baselines that will be drawn.
func layoutText(face font.Face, text string, width, height int, spacing float64, singleLine bool) ([]string, int, bool) {
	var lines []string
	for _, paragraph := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.TrimSpace(paragraph) == "" {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, wrapToWidth(face, paragraph, width)...)
	}
	if len(lines) == 0 || (singleLine && len(lines) != 1) {
		return nil, 0, false
	}
	for _, line := range lines {
		if font.MeasureString(face, line).Ceil() > width {
			return nil, 0, false
		}
	}
	metrics := face.Metrics()
	lineHeight := max(1, int(math.Round(float64(metrics.Height.Ceil())*spacing)))
	used := metrics.Ascent.Ceil() + metrics.Descent.Ceil() + (len(lines)-1)*lineHeight
	return lines, lineHeight, used <= height
}

// fitTextFace selects the largest size that fits with a 5% inset on each side.
func fitTextFace(ttf *sfnt.Font, layer TextLayer, spacing float64, width, height int) (font.Face, []string, int, error) {
	ceiling := min(300, max(8, layer.Size))
	if layer.Kind == "heading" {
		ceiling = 100
	}
	if layer.Kind == "caption" {
		ceiling = 300
	}
	low, high, best := 8, ceiling, 0
	for low <= high {
		size := (low + high) / 2
		face, err := opentype.NewFace(ttf, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return nil, nil, 0, err
		}
		_, _, fits := layoutText(face, layer.Text, width, height, spacing, layer.Kind == "heading")
		face.Close()
		if fits {
			best = size
			low = size + 1
		} else {
			high = size - 1
		}
	}
	if best == 0 {
		return nil, nil, 0, fmt.Errorf("text does not fit its area at the minimum size")
	}
	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{Size: float64(best), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, nil, 0, err
	}
	lines, lineHeight, _ := layoutText(face, layer.Text, width, height, spacing, layer.Kind == "heading")
	return face, lines, lineHeight, nil
}

// Keep the source position when it is clear. Otherwise find the nearest
// available rectangle of the same size. Full-bleed layouts retain their
// source placement when there is no free space.
func placeTemplateText(layer TextLayer, canvas Canvas, slots []Slot) TextLayer {
	if layer.Width <= 0 || layer.Height <= 0 || layer.Width > canvas.Width || layer.Height > canvas.Height {
		return layer
	}
	occupied := make([]image.Rectangle, 0, len(slots))
	for _, slot := range slots {
		occupied = append(occupied, image.Rect(slot.X, slot.Y, slot.X+slot.Width, slot.Y+slot.Height))
	}
	clear := func(x, y int) bool {
		box := image.Rect(x, y, x+layer.Width, y+layer.Height)
		for _, photo := range occupied {
			if box.Overlaps(photo) {
				return false
			}
		}
		return true
	}
	if clear(layer.X, layer.Y) {
		return layer
	}
	xs := []int{0, canvas.Width - layer.Width, layer.X}
	ys := []int{0, canvas.Height - layer.Height, layer.Y}
	for _, photo := range occupied {
		xs = append(xs, photo.Min.X-layer.Width, photo.Max.X)
		ys = append(ys, photo.Min.Y-layer.Height, photo.Max.Y)
	}
	best := math.Inf(1)
	originX, originY := layer.X, layer.Y
	for _, x := range xs {
		for _, y := range ys {
			if x < 0 || y < 0 || x+layer.Width > canvas.Width || y+layer.Height > canvas.Height || !clear(x, y) {
				continue
			}
			distance := math.Hypot(float64(x-originX), float64(y-originY))
			if distance < best {
				best = distance
				layer.X, layer.Y = x, y
			}
		}
	}
	return layer
}

func drawTextLayer(canvas *image.RGBA, layer TextLayer) error {
	if strings.TrimSpace(layer.Text) == "" {
		return nil
	}
	if layer.Width < 1 || layer.Height < 1 || layer.Width > 4096 || layer.Height > 4096 || layer.Size < 8 || layer.Size > 300 || math.IsNaN(layer.Rotation) || math.IsInf(layer.Rotation, 0) {
		return fmt.Errorf("invalid text dimensions or size")
	}
	data, ok := textFont(layer.Font)
	if !ok {
		return fmt.Errorf("unknown font %q", layer.Font)
	}
	ttf, err := sfnt.Parse(data)
	if err != nil {
		return err
	}
	ink := color.Color(color.White)
	if layer.Color != "" {
		ink, err = parseHexColor(layer.Color)
		if err != nil {
			return err
		}
	}
	if layer.Align != "" && layer.Align != "left" && layer.Align != "center" && layer.Align != "right" {
		return fmt.Errorf("invalid alignment")
	}
	spacing := layer.LineSpacing
	if spacing == 0 {
		spacing = 1.2
	}
	if spacing < 1 || spacing > 3 || math.IsNaN(spacing) {
		return fmt.Errorf("invalid line spacing")
	}
	marginX, marginY := max(1, layer.Width/20), max(1, layer.Height/20)
	innerWidth, innerHeight := layer.Width-2*marginX, layer.Height-2*marginY
	face, lines, lineHeight, err := fitTextFace(ttf, layer, spacing, innerWidth, innerHeight)
	if err != nil {
		return err
	}
	defer face.Close()
	// Render glyph coverage first, then apply the requested color to that mask.
	mask := image.NewAlpha(image.Rect(0, 0, layer.Width, layer.Height))
	drawer := font.Drawer{Dst: mask, Src: image.White, Face: face}
	usedHeight := face.Metrics().Ascent.Ceil() + face.Metrics().Descent.Ceil() + (len(lines)-1)*lineHeight
	baseline := marginY + (innerHeight-usedHeight)/2 + face.Metrics().Ascent.Ceil()
	for _, line := range lines {
		width := font.MeasureString(face, line).Ceil()
		x := marginX
		if layer.Align == "center" {
			x = (layer.Width - width) / 2
		}
		if layer.Align == "right" {
			x = layer.Width - marginX - width
		}
		drawer.Dot = fixed.P(x, baseline)
		drawer.DrawString(line)
		baseline += lineHeight
	}
	box := image.NewRGBA(mask.Bounds())
	draw.DrawMask(box, box.Bounds(), image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Over)
	var placed image.Image = box
	if layer.Rotation != 0 {
		placed = imaging.Rotate(box, layer.Rotation, color.Transparent)
	}
	x := layer.X + (layer.Width-placed.Bounds().Dx())/2
	y := layer.Y + (layer.Height-placed.Bounds().Dy())/2
	draw.Draw(canvas, image.Rect(x, y, x+placed.Bounds().Dx(), y+placed.Bounds().Dy()), placed, placed.Bounds().Min, draw.Over)
	return nil
}
