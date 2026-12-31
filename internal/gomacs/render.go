package gomacs

import (
	"fmt"
	"math"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/gomacs/term"
	termutil "github.com/alexript/tasking/internal/gomacs/termutil"
	"github.com/mattn/go-runewidth"
)

var redrawLock *sync.Mutex

func init() {
	redrawLock = &sync.Mutex{}
}

func nextTabStop(rx int) int {
	tabsize := Global.Tabsize
	if tabsize <= 0 {
		tabsize = 4
	}
	return tabsize - rx%tabsize
}

func (row *EditorRow) cxToRx(cx int) int {
	rx := 0
	for i, rv := range row.Data {
		if i >= cx {
			break
		}
		if rv == '\t' {
			rx += nextTabStop(rx)
		} else {
			rx += termutil.Runewidth(rv)
		}
	}
	return rx
}

func editorRowCxToRx(row *EditorRow) int {
	return row.cxToRx(Global.CurrentB.cx)
}

func editorRowRxToCx(row *EditorRow, rx int) int {
	cur_rx := 0
	var cx int
	for cx = 0; cx < row.Size; {
		rv, len := utf8.DecodeRuneInString(row.Data[cx:])
		if rv == '\t' {
			cur_rx += nextTabStop(rx)
		} else {
			cur_rx += termutil.Runewidth(rv)
		}
		if cur_rx > rx {
			return cx
		}
		cx += len
	}
	return cx
}

func editorRefreshScreen() {
	redrawLock.Lock()
	CurrentScreen().Clear(term.ColorDefault, term.ColorDefault)
	sx, sy := CurrentScreen().Size()
	Global.WindowTree.draw(0, 0, sx, sy-2)
	editorDrawPrompt(sy)
	CurrentScreen().Flush()
	redrawLock.Unlock()
}

func trimString(s string, coloff int) (string, int) {
	if coloff == 0 {
		return s, 0
	}
	if coloff < len(s) {
		rw := 0
		for i, ru := range s {
			if rw >= coloff {
				return s[i:], i
			}
			rw += termutil.Runewidth(ru)
		}
	}
	return "", 0
}

func editorDrawRows(startx, starty, sx, sy int, buf *EditorBuffer, gutsize int) {
	for y := starty; y < sy; y++ {
		filerow := (y - starty) + buf.rowoff
		if filerow >= buf.NumRows {
			if buf.hasMode("tilde-mode") {
				CurrentScreen().SetCell(startx+gutsize, y, '~', term.ColorBlue, term.ColorDefault)
			}
		} else {
			row := buf.Rows[filerow]
			if gutsize > 0 {
				termutil.Printstring(runewidth.FillLeft(LineNrToString(buf.Rows[filerow].idx+1), gutsize-2), startx, y)
				termutil.PrintRune(startx+gutsize-2, y, '│', term.ColorDefault)
				if row.coloff > 0 {
					termutil.PrintRune(startx+gutsize-1, y, '←', term.ColorDefault)
				}
			}
			if row.coloff < row.RenderSize {
				ts, off := trimString(row.Render, row.coloff)
				row.Print(startx+gutsize, y, row.coloff, off, sx-gutsize, ts, buf)
			}
			if row.coloff > 0 && gutsize == 0 {
				termutil.PrintRune(startx, y, '←', term.ColorDefault)
			}
		}
	}
}

func editorDrawRowsFocused(startx, starty, sx, sy int, buf *EditorBuffer, gutsize int) {
	CurrentScreen().SetCursor(startx, starty)
	for y := starty; y < sy; y++ {
		filerow := (y - starty) + buf.rowoff
		if filerow >= buf.NumRows {
			if buf.hasMode("tilde-mode") {
				CurrentScreen().SetCell(startx+gutsize, y, '~', term.ColorBlue, term.ColorDefault)
			}
		} else {
			row := buf.Rows[filerow]
			if gutsize > 0 {
				termutil.Printstring(runewidth.FillLeft(LineNrToString(buf.Rows[filerow].idx+1), gutsize-2), startx, y)
				termutil.PrintRune(startx+gutsize-2, y, '│', term.ColorDefault)
				if row.coloff > 0 {
					termutil.PrintRune(startx+gutsize-1, y, '←', term.ColorDefault)
				}
			}
			if filerow == buf.cy {
				CurrentScreen().SetCursor(startx+gutsize, y)
			}
			if row.coloff < row.RenderSize {
				ts, off := trimString(row.Render, row.coloff)
				if filerow == buf.cy {
					row.PrintWCursor(startx+gutsize, y, row.coloff, off, sx-gutsize, ts, buf)
				} else {
					row.Print(startx+gutsize, y, row.coloff, off, sx-gutsize, ts, buf)
				}
			}
			if row.coloff > 0 && gutsize == 0 {
				termutil.PrintRune(startx, y, '←', term.ColorDefault)
			}
		}
	}
}

func editorUpdateStatus(buf *EditorBuffer) string {
	fn := buf.getRenderName()
	dc := '-'
	if buf.Dirty {
		dc = '*'
	}
	if buf.hasMode("column-bytes-mode") || buf.NumRows == 0 {
		return fmt.Sprintf("-%c %s - (%s) %d:%d", dc, fn, buf.MajorMode,
			buf.cy+1, buf.cx)
	}
	return fmt.Sprintf("-%c %s - (%s) %d:%d", dc, fn, buf.MajorMode,
		buf.cy+1, buf.Rows[buf.cy].cxToRx(buf.cx))
}

func GetScreenSize() (int, int) {
	x, _ := CurrentScreen().Size()
	return x, Global.CurrentBHeight
}

func editorDrawStatusLine(x, y, wx int, t *winTree) {
	buf := t.buf
	// Get & draw the standard Emacs line
	line := editorUpdateStatus(buf)
	rx := x
	maxrx := x + wx
	for _, ru := range line {
		CurrentScreen().SetCell(rx, y, ru,
			term.ColorDefault|term.AttrReverse,
			term.ColorDefault)
		rx += termutil.Runewidth(ru)
		if rx >= maxrx {
			// Truncate if it's too long
			CurrentScreen().SetCell(rx, y, ' ',
				term.ColorDefault|term.AttrReverse,
				term.ColorDefault)
			return
		}
	}
	CurrentScreen().SetCell(rx, y, ' ', term.ColorDefault|term.AttrReverse,
		term.ColorDefault)

	// Draw some flexi space
	var ix int
	for ix = rx + 1; ix < maxrx-7; ix++ {
		if t.focused {
			CurrentScreen().SetCell(ix, y, '-',
				term.ColorDefault|term.AttrReverse,
				term.ColorDefault)
		} else {
			CurrentScreen().SetCell(ix, y, ' ',
				term.ColorDefault|term.AttrReverse,
				term.ColorDefault)
		}
	}

	// Draw the end label (%age through the buffer)
	el := calcEndLabel(buf)
	for _, ru := range el {
		CurrentScreen().SetCell(ix, y, ru,
			term.ColorDefault|term.AttrReverse,
			term.ColorDefault)
		ix++
		if ix >= maxrx {
			// Truncate if it's too long
			return
		}
	}
	for ix < maxrx {
		if t.focused {
			CurrentScreen().SetCell(ix, y, '-',
				term.ColorDefault|term.AttrReverse,
				term.ColorDefault)
		} else {
			CurrentScreen().SetCell(ix, y, ' ',
				term.ColorDefault|term.AttrReverse,
				term.ColorDefault)
		}
		ix++
	}
}

func calcEndLabel(buf *EditorBuffer) string {
	if buf.NumRows == 0 {
		return " Emp "
	} else if Global.CurrentBHeight >= buf.NumRows {
		return " All "
	} else if buf.rowoff+Global.CurrentBHeight >= buf.NumRows {
		return " Bot "
	} else if buf.rowoff == 0 {
		return " Top "
	} else {
		perc := float64(buf.rowoff) / float64(buf.NumRows)
		return fmt.Sprintf(" %2d%% ", int(perc*100))
	}
}

func editorDrawPrompt(y int) {
	termutil.Printstring(Global.Prompt+"-> "+Global.Input, 0, y-1)
}

func NumStrWidth(num int) int {
	return int(math.Log10(float64(num))) + 1
}

func GetGutterWidth(NumRows int) int {
	return NumStrWidth(NumRows) + 2
}

func LineNrToString(num int) string {
	return strconv.Itoa(num)
}
