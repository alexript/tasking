// Package term provides the local terminal types, constants, and buffered
// cell/event state used by gomacs instead of the external termbox dependency.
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

type Cell struct {
	Ch rune
	Fg Attribute
	Bg Attribute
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

type state struct {
	mu        sync.Mutex
	width     int
	height    int
	inputMode InputMode
	cx        int
	cy        int
	hidden    bool
	cells     map[[2]int]Cell
	events    chan Event
}

var terminal = state{
	width:  80,
	height: 24,
	events: make(chan Event, 256),
	cells:  make(map[[2]int]Cell),
}

func Init() error {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	if terminal.events == nil {
		terminal.events = make(chan Event, 256)
	}
	if terminal.cells == nil {
		terminal.cells = make(map[[2]int]Cell)
	}
	return nil
}

func Close() {}

func SetInputMode(mode InputMode) InputMode {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	terminal.inputMode = mode
	return mode
}

func InputModeValue() InputMode {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	return terminal.inputMode
}

func Size() (int, int) {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	return terminal.width, terminal.height
}

func SetSize(width, height int) {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	if width <= 0 || height <= 0 {
		return
	}
	terminal.width, terminal.height = width, height
	terminal.cells = make(map[[2]int]Cell)
}

func PostEvent(ev Event) {
	terminal.mu.Lock()
	events := terminal.events
	terminal.mu.Unlock()
	events <- ev
}

func PollEvent() Event {
	terminal.mu.Lock()
	events := terminal.events
	terminal.mu.Unlock()
	return <-events
}

func TryPollEvent() (Event, bool) {
	terminal.mu.Lock()
	events := terminal.events
	terminal.mu.Unlock()
	select {
	case ev := <-events:
		return ev, true
	default:
		return Event{}, false
	}
}

func SetCursor(x, y int) {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	terminal.cx, terminal.cy, terminal.hidden = x, y, false
}

func HideCursor() {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	terminal.hidden = true
}

func Cursor() (int, int, bool) {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	return terminal.cx, terminal.cy, terminal.hidden
}

func Clear(fg, bg Attribute) {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	terminal.cells = make(map[[2]int]Cell)
}

func SetCell(x, y int, ch rune, fg, bg Attribute) {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	if x < 0 || y < 0 || x >= terminal.width || y >= terminal.height {
		return
	}
	terminal.cells[[2]int{x, y}] = Cell{Ch: ch, Fg: fg, Bg: bg}
}

func CellAt(x, y int) Cell {
	terminal.mu.Lock()
	defer terminal.mu.Unlock()
	return terminal.cells[[2]int{x, y}]
}

func Flush() {}
