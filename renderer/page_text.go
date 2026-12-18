package renderer

import (
	"image"
	"image/color"
	"image/draw"
	"strings"

	"github.com/disintegration/imaging"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func drawPageText(canvas *image.RGBA, pageText PageText, area TextArea) {
	band := image.Rect(area.X, area.Y, area.X+area.Width, area.Y+area.Height).Intersect(canvas.Bounds())
	if band.Empty() {
		return
	}
	draw.Draw(canvas, band, &image.Uniform{C: color.RGBA{R: 20, G: 28, B: 26, A: 242}}, image.Point{}, draw.Over)

	textLayer := image.NewRGBA(image.Rect(0, 0, max(1, band.Dx()/2), max(1, band.Dy()/2)))
	marginX := int(float64(textLayer.Bounds().Dx()) * 0.055)
	maxTextWidth := int(float64(textLayer.Bounds().Dx()) * 0.89)
	baseline := 24
	face := basicfont.Face7x13
	headingLines := wrapToWidth(face, pageText.Heading, maxTextWidth)
	if len(headingLines) > 2 {
		headingLines = headingLines[:2]
		headingLines[1] = ellipsize(face, headingLines[1], maxTextWidth)
	}
	for _, line := range headingLines {
		drawLine(textLayer, face, color.RGBA{R: 244, G: 184, B: 150, A: 255}, marginX, baseline, strings.ToUpper(line))
		baseline += 18
	}
	if len(headingLines) > 0 {
		baseline += 7
	}
	bodyLines := wrapToWidth(face, strings.TrimSpace(pageText.Text), maxTextWidth)
	maxBodyLines := max(1, (textLayer.Bounds().Dy()-baseline-8)/17)
	if len(bodyLines) > maxBodyLines {
		bodyLines = bodyLines[:maxBodyLines]
		bodyLines[maxBodyLines-1] = ellipsize(face, bodyLines[maxBodyLines-1], maxTextWidth)
	}
	for _, line := range bodyLines {
		if baseline > textLayer.Bounds().Max.Y-5 {
			break
		}
		drawLine(textLayer, face, color.RGBA{R: 248, G: 246, B: 238, A: 255}, marginX, baseline, line)
		baseline += 17
	}
	scaledText := imaging.Resize(textLayer, band.Dx(), band.Dy(), imaging.NearestNeighbor)
	draw.Draw(canvas, band, scaledText, image.Point{}, draw.Over)
}

func drawLine(dst *image.RGBA, face font.Face, textColor color.Color, x, baseline int, text string) {
	drawer := font.Drawer{Dst: dst, Src: image.NewUniform(textColor), Face: face, Dot: fixed.P(x, baseline)}
	drawer.DrawString(text)
}

func wrapToWidth(face font.Face, text string, width int) []string {
	var lines []string
	for _, paragraph := range strings.Split(strings.TrimSpace(text), "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			continue
		}
		line := words[0]
		for _, word := range words[1:] {
			candidate := line + " " + word
			if font.MeasureString(face, candidate).Ceil() <= width {
				line = candidate
				continue
			}
			lines = append(lines, line)
			line = word
		}
		lines = append(lines, line)
	}
	return lines
}

func ellipsize(face font.Face, text string, width int) string {
	runes := []rune(strings.TrimSpace(text))
	for len(runes) > 0 {
		candidate := string(runes) + "…"
		if font.MeasureString(face, candidate).Ceil() <= width {
			return candidate
		}
		runes = runes[:len(runes)-1]
	}
	return "…"
}
