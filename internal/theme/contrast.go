package theme

import (
	"fmt"
	"math"

	"github.com/gdamore/tcell/v2"
)

const minTextContrastRatio = 4.5

type textContrastPair struct {
	name       string
	foreground tcell.Color
	background tcell.Color
}

func textContrastPairs(t Theme) []textContrastPair {
	s := t.Styles
	return []textContrastPair{
		{"label", t.Muted, s.PrimitiveBackgroundColor},
		{"text/plain", s.PrimaryTextColor, s.PrimitiveBackgroundColor},
		{"text/secondary", s.SecondaryTextColor, s.PrimitiveBackgroundColor},
		{"accent/data", t.Accent, s.PrimitiveBackgroundColor},
		{"graphics/kind", s.GraphicsColor, s.PrimitiveBackgroundColor},
		{"tertiary/text", s.TertiaryTextColor, s.PrimitiveBackgroundColor},
		{"field/display", s.PrimaryTextColor, s.ContrastBackgroundColor},
		{"dropdown/options", s.PrimaryTextColor, s.MoreContrastBackgroundColor},
		{"selection/row", s.PrimitiveBackgroundColor, s.PrimaryTextColor},
		{"button/activated", s.PrimitiveBackgroundColor, t.Highlight},
		{"status", t.Highlight, s.PrimitiveBackgroundColor},
		{"error", t.Error, s.PrimitiveBackgroundColor},
		{"button/unselected", t.ButtonText, t.ButtonBackground},
		{"button/disabled", t.ButtonDisabledText, t.ButtonBackground},
		{"button/standalone-focus", s.InverseTextColor, s.PrimaryTextColor},
		{"focus/marker", t.Highlight, s.ContrastBackgroundColor},
	}
}

func lowContrastFailures(t Theme) []string {
	seen := map[[2]int32]bool{}
	var failures []string
	for _, pair := range textContrastPairs(t) {
		foregroundHex, backgroundHex := pair.foreground.Hex(), pair.background.Hex()
		key := [2]int32{foregroundHex, backgroundHex}
		if key[0] > key[1] {
			key[0], key[1] = key[1], key[0]
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		ratio := contrastRatio(pair.foreground, pair.background)
		if ratio < minTextContrastRatio {
			failures = append(failures, fmt.Sprintf("%s: fg=#%06x on bg=#%06x ratio=%.2f (need >=4.5)",
				pair.name, uint32(foregroundHex)&0xffffff, uint32(backgroundHex)&0xffffff, ratio))
		}
	}
	return failures
}

// ContrastRatio computes the WCAG 2.1 contrast ratio between two colors.
func ContrastRatio(foreground, background tcell.Color) float64 {
	return contrastRatio(foreground, background)
}

func contrastRatio(foreground, background tcell.Color) float64 {
	foregroundValue := foreground.Hex()
	backgroundValue := background.Hex()
	channel := func(value int32, shift uint) float64 {
		component := float64((value>>shift)&0xff) / 255
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	luminance := func(value int32) float64 {
		return 0.2126*channel(value, 16) + 0.7152*channel(value, 8) + 0.0722*channel(value, 0)
	}
	left, right := luminance(foregroundValue), luminance(backgroundValue)
	if left < right {
		left, right = right, left
	}
	return (left + 0.05) / (right + 0.05)
}
