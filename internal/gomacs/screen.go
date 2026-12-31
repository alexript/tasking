package gomacs

import (
	"sync"

	"github.com/gdamore/tcell/v2"

	"github.com/alexript/tasking/internal/gomacs/term"
	"github.com/alexript/tasking/internal/gomacs/termutil"
)

// Screen is the gomacs output abstraction: size in logical cells, SetCell,
// Clear, Flush, and cursor placement inside the widget's logical coordinate
// space. Logical (0,0) corresponds to the widget's top-left corner.
type Screen = term.Screen

var currentScreen struct {
	sync.RWMutex
	screen Screen
}

var defaultScreen = term.NewMemoryScreen(80, 24)

func init() {
	currentScreen.screen = defaultScreen
	termutil.SetScreen(defaultScreen)
}

// SetScreen attaches the screen used by editor rendering and termutil helpers.
// Passing nil restores the shared default in-memory screen.
func SetScreen(s Screen) {
	if s == nil {
		s = defaultScreen
	}
	currentScreen.Lock()
	currentScreen.screen = s
	currentScreen.Unlock()
	termutil.SetScreen(s)
}

// CurrentScreen returns the screen currently used for editor output.
func CurrentScreen() Screen {
	currentScreen.RLock()
	defer currentScreen.RUnlock()
	return currentScreen.screen
}

// TCellScreen implements Screen over tcell.Screen with an origin and a
// clip-rect so all writes land strictly inside the widget region within tview.
type TCellScreen struct {
	mu      sync.Mutex
	target  tcell.Screen
	originX int
	originY int
	width   int
	height  int
	clipX   int
	clipY   int
	clipW   int
	clipH   int
}

// NewTCellScreen wraps target as a widget-local screen of size width x height
// starting at screen coordinates (originX, originY). Non-positive width or
// height defaults to the remaining extent of target from the origin.
func NewTCellScreen(target tcell.Screen, originX, originY, width, height int) *TCellScreen {
	if target == nil {
		return nil
	}
	if width <= 0 || height <= 0 {
		tw, th := target.Size()
		if width <= 0 {
			width = tw - originX
			if width < 0 {
				width = 0
			}
		}
		if height <= 0 {
			height = th - originY
			if height < 0 {
				height = 0
			}
		}
	}
	return &TCellScreen{
		target: target, originX: originX, originY: originY,
		width: width, height: height, clipW: width, clipH: height,
	}
}

// Resize updates the logical region dimensions and resets the clip rect to
// the full region.
func (s *TCellScreen) Resize(width, height int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if width < 0 || height < 0 {
		return
	}
	s.width, s.height = width, height
	s.clipX, s.clipY, s.clipW, s.clipH = 0, 0, width, height
}

// SetOrigin moves the widget region's top-left screen coordinate.
func (s *TCellScreen) SetOrigin(originX, originY int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.originX, s.originY = originX, originY
}

// SetClipRect sets the active clip rectangle in logical widget coordinates.
// Writes outside this rectangle (and outside the region itself) are ignored.
func (s *TCellScreen) SetClipRect(x, y, width, height int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clipX, s.clipY, s.clipW, s.clipH = x, y, width, height
}

func (s *TCellScreen) Size() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.width, s.height
}

func (s *TCellScreen) inBounds(x, y int) bool {
	return x >= 0 && y >= 0 && x < s.width && y < s.height &&
		x >= s.clipX && x < s.clipX+s.clipW && y >= s.clipY && y < s.clipY+s.clipH
}

func (s *TCellScreen) SetCell(x, y int, ch rune, fg, bg term.Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inBounds(x, y) || ch == 0 {
		return
	}
	s.target.SetContent(s.originX+x, s.originY+y, ch, nil, tcellStyle(fg, bg))
}

func (s *TCellScreen) Clear(fg, bg term.Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	x0, y0, x1, y1 := s.boundsIntersection()
	style := tcellStyle(fg, bg)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			s.target.SetContent(s.originX+x, s.originY+y, ' ', nil, style)
		}
	}
}

func (s *TCellScreen) boundsIntersection() (x0, y0, x1, y1 int) {
	x0 = maxInt(0, s.clipX)
	y0 = maxInt(0, s.clipY)
	x1 = minInt(s.width, s.clipX+s.clipW)
	y1 = minInt(s.height, s.clipY+s.clipH)
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	return x0, y0, x1, y1
}

func (s *TCellScreen) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.target.Show()
}

func (s *TCellScreen) SetCursor(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.inBounds(x, y) {
		s.target.HideCursor()
		return
	}
	s.target.ShowCursor(s.originX+x, s.originY+y)
}

func (s *TCellScreen) HideCursor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.target.HideCursor()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func tcellStyle(fg, bg term.Attribute) tcell.Style {
	style := tcell.StyleDefault.Foreground(tcellColor(fg)).Background(tcellColor(bg))
	if (fg|bg)&term.AttrReverse != 0 {
		style = style.Reverse(true)
	}
	if (fg|bg)&term.AttrBold != 0 {
		style = style.Bold(true)
	}
	return style
}

func tcellColor(attr term.Attribute) tcell.Color {
	if r, g, b, ok := term.RGBFromAttribute(attr); ok {
		return tcell.NewRGBColor(int32(r), int32(g), int32(b))
	}
	switch attr & 0xFF {
	case term.ColorDefault:
		return tcell.ColorDefault
	case term.ColorBlack:
		return tcell.ColorBlack
	case term.ColorRed:
		return tcell.ColorRed
	case term.ColorGreen:
		return tcell.ColorGreen
	case term.ColorYellow:
		return tcell.ColorYellow
	case term.ColorBlue:
		return tcell.ColorBlue
	case term.ColorMagenta:
		return tcell.NewHexColor(0x800080)
	case term.ColorCyan:
		return tcell.NewHexColor(0x008080)
	case term.ColorWhite:
		return tcell.ColorWhite
	case term.ColorDarkGray:
		return tcell.ColorDarkGray
	case term.ColorLightRed:
		return tcell.NewHexColor(0xFF5555)
	case term.ColorLightGreen:
		return tcell.ColorLightGreen
	case term.ColorLightYellow:
		return tcell.ColorLightYellow
	case term.ColorLightBlue:
		return tcell.ColorLightBlue
	case term.ColorLightMagenta:
		return tcell.NewHexColor(0xFF55FF)
	case term.ColorLightCyan:
		return tcell.ColorLightCyan
	case term.ColorLightGray:
		return tcell.NewHexColor(0xD3D3D3)
	default:
		return tcell.ColorDefault
	}
}
