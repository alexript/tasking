// Package term provides terminal event types and the Screen interface shared
// by gomacs without importing an external termbox library.
package term

import "sync"

type (
	InputMode int
	EventType uint8
	Modifier  uint8
	Key       uint16
	Attribute uint64
)

type Event struct {
	Type   EventType
	Mod    Modifier
	Key    Key
	Ch     rune
	Width  int
	Height int
	Err    error
	MouseX int
	MouseY int
	N      int
}

const AttrRGB Attribute = 1 << 24

func RGBAttribute(r, g, b uint8) Attribute {
	return AttrRGB | Attribute(r)<<16 | Attribute(g)<<8 | Attribute(b)
}

func RGBFromAttribute(attr Attribute) (r, g, b uint8, ok bool) {
	if attr&AttrRGB == 0 {
		return 0, 0, 0, false
	}
	return uint8((attr >> 16) & 0xff), uint8((attr >> 8) & 0xff), uint8(attr & 0xff), true
}

type Cell struct {
	Ch rune
	Fg Attribute
	Bg Attribute
}

// Screen abstracts terminal output over a logical region (size in cells).
// Implementations translate logical (0,0) coordinates to their own origin.
type Screen interface {
	Size() (int, int)
	SetCell(x, y int, ch rune, fg, bg Attribute)
	Clear(fg, bg Attribute)
	Flush()
	SetCursor(x, y int)
	HideCursor()
}

const (
	KeyF1 Key = 0xFFFF - iota
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
	KeyInsert
	KeyDelete
	KeyHome
	KeyEnd
	KeyPgup
	KeyPgdn
	KeyArrowUp
	KeyArrowDown
	KeyArrowLeft
	KeyArrowRight
	keyMin
	MouseLeft
	MouseMiddle
	MouseRight
	MouseRelease
	MouseWheelUp
	MouseWheelDown
)

const (
	KeyCtrlSpace      Key = 0x00
	KeyCtrlA          Key = 0x01
	KeyCtrlB          Key = 0x02
	KeyCtrlC          Key = 0x03
	KeyCtrlD          Key = 0x04
	KeyCtrlE          Key = 0x05
	KeyCtrlF          Key = 0x06
	KeyCtrlG          Key = 0x07
	KeyBackspace      Key = 0x08
	KeyTab            Key = 0x09
	KeyCtrlJ          Key = 0x0A
	KeyEnter          Key = 0x0D
	KeyCtrlN          Key = 0x0E
	KeyCtrlP          Key = 0x10
	KeyCtrlQ          Key = 0x11
	KeyCtrlS          Key = 0x13
	KeyCtrlU          Key = 0x15
	KeyCtrlV          Key = 0x16
	KeyCtrlW          Key = 0x17
	KeyCtrlX          Key = 0x18
	KeyCtrlY          Key = 0x19
	KeyCtrlZ          Key = 0x1A
	KeyEsc            Key = 0x1B
	KeyCtrlBackslash  Key = 0x1C
	KeyCtrlUnderscore Key = 0x1F
	KeySpace          Key = 0x20
	KeyBackspace2     Key = 0x7F
)

const (
	ModAlt Modifier = 1 << iota
	ModMotion
	ModCtrl
	ModShift
)

const (
	ColorDefault Attribute = iota
	ColorBlack
	ColorRed
	ColorGreen
	ColorYellow
	ColorBlue
	ColorMagenta
	ColorCyan
	ColorWhite
	ColorDarkGray
	ColorLightRed
	ColorLightGreen
	ColorLightYellow
	ColorLightBlue
	ColorLightMagenta
	ColorLightCyan
	ColorLightGray
)

const (
	AttrBold Attribute = 1 << (iota + 9)
	AttrBlink
	AttrHidden
	AttrDim
	AttrUnderline
	AttrCursive
	AttrReverse
)

const (
	InputEsc InputMode = 1 << iota
	InputAlt
	InputMouse
	InputCurrent InputMode = 0
)

const (
	EventKey EventType = iota
	EventResize
	EventMouse
	EventError
	EventInterrupt
	EventRaw
	EventNone
)

// MemoryScreen is an in-memory Screen implementation used by default before a
// tcell widget screen is attached and in tests.
type MemoryScreen struct {
	mu     sync.Mutex
	width  int
	height int
	cx     int
	cy     int
	hidden bool
	cells  map[[2]int]Cell
}

func NewMemoryScreen(width, height int) *MemoryScreen {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	return &MemoryScreen{width: width, height: height, hidden: true, cells: make(map[[2]int]Cell)}
}

func (s *MemoryScreen) Size() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.width, s.height
}

func (s *MemoryScreen) SetSize(width, height int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if width > 0 && height > 0 {
		s.width, s.height = width, height
	}
}

func (s *MemoryScreen) SetCell(x, y int, ch rune, fg, bg Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if x < 0 || y < 0 || x >= s.width || y >= s.height {
		return
	}
	s.cells[[2]int{x, y}] = Cell{Ch: ch, Fg: fg, Bg: bg}
}

func (s *MemoryScreen) CellAt(x, y int) Cell {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cells[[2]int{x, y}]
}

func (s *MemoryScreen) Clear(_, _ Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cells = make(map[[2]int]Cell)
}

func (s *MemoryScreen) Flush() {}

func (s *MemoryScreen) SetCursor(x, y int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cx, s.cy, s.hidden = x, y, false
}

func (s *MemoryScreen) HideCursor() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hidden = true
}

func (s *MemoryScreen) Cursor() (int, int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cx, s.cy, s.hidden
}

var inputQueue = struct {
	sync.Mutex
	events    chan Event
	inputMode InputMode
}{events: make(chan Event, 256)}

func Init() error {
	inputQueue.Lock()
	defer inputQueue.Unlock()
	if inputQueue.events == nil {
		inputQueue.events = make(chan Event, 256)
	}
	return nil
}

func Close() {}

func SetInputMode(mode InputMode) InputMode {
	inputQueue.Lock()
	defer inputQueue.Unlock()
	inputQueue.inputMode = mode
	return mode
}

func InputModeValue() InputMode {
	inputQueue.Lock()
	defer inputQueue.Unlock()
	return inputQueue.inputMode
}

func PostEvent(ev Event) {
	inputQueue.Lock()
	events := inputQueue.events
	inputQueue.Unlock()
	events <- ev
}

func PollEvent() Event {
	inputQueue.Lock()
	events := inputQueue.events
	inputQueue.Unlock()
	return <-events
}

func TryPollEvent() (Event, bool) {
	inputQueue.Lock()
	events := inputQueue.events
	inputQueue.Unlock()
	select {
	case ev := <-events:
		return ev, true
	default:
		return Event{}, false
	}
}
