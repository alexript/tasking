package ux

// ControlAtPoint returns the visible, enabled control whose bounds contain
// the point (x, y). Overlapping controls resolve to the most specific one —
// the control with the smallest bounds area. The second return value is false
// when no control matches.
func ControlAtPoint(snapshot UXSnapshot, x, y int) (ControlSnapshot, bool) {
	var match ControlSnapshot
	matchArea := 0
	for _, control := range snapshot.Controls {
		if !control.Visible || !control.Enabled {
			continue
		}
		bounds := control.Bounds
		area := bounds.Width * bounds.Height
		if area <= 0 {
			continue
		}
		if x < bounds.X || x >= bounds.X+bounds.Width || y < bounds.Y || y >= bounds.Y+bounds.Height {
			continue
		}
		if match.ControlID == "" || area < matchArea {
			match = control
			matchArea = area
		}
	}
	return match, match.ControlID != ""
}
