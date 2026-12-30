package theme

import (
	"math"

	"github.com/gdamore/tcell/v2"
)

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
