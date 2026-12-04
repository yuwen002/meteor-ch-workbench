package fyneapp

import (
	"image/color"
	"reflect"
	"strings"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const sqlEditorMaxLines = 3000
const sqlEditorMaxTokens = 30000

type sqlEditor struct {
	*widget.Entry

	view       *widget.TextGrid
	codeTheme  *container.ThemeOverride
	inputTheme *container.ThemeOverride
	entryTheme transparentEntryTheme
	base       fyne.Theme
	highlight  bool
	focused    bool

	columnsHint func() []string
	tablesHint  func() []string

	popup     *widget.PopUp
	popupList *widget.List
	items     []completionItem

	stopFixer chan struct{}
}

func newSQLEditor() *sqlEditor {
	e := &sqlEditor{highlight: true}
	e.Entry = widget.NewMultiLineEntry()
	e.Entry.MultiLine = true
	e.Entry.Wrapping = fyne.TextWrapOff
	e.Entry.Scroll = fyne.ScrollNone
	e.Entry.TextStyle = fyne.TextStyle{Monospace: true}
	e.Entry.SetPlaceHolder("")
	e.Entry.OnChanged = func(_ string) {
		e.refreshView()
		e.fixEntryTheme()
	}
	e.view = widget.NewTextGrid()
	e.view.Scroll = fyne.ScrollNone
	e.refreshView()
	return e
}

func (e *sqlEditor) EditorObject() fyne.CanvasObject {
	base := e.baseTheme()
	e.entryTheme = transparentEntryTheme{Theme: base}

	_ = e.Entry.MinSize()
	_ = e.view.MinSize()

	border := base.Size(theme.SizeNameInputBorder)
	e.codeTheme = container.NewThemeOverride(
		container.New(&sqlCodeLayout{
			topOffset:    border * 2,
			bottomOffset: border * 2,
		}, e.view),
		transparentTextGridTheme{Theme: base},
	)
	e.inputTheme = container.NewThemeOverride(e.Entry, e.entryTheme)

	content := container.NewStack(e.codeTheme, e.inputTheme)
	scroll := container.NewScroll(content)

	e.stopFixer = make(chan struct{})
	go e.themeFixerLoop()

	return scroll
}

func (e *sqlEditor) themeFixerLoop() {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-e.stopFixer:
			return
		case <-t.C:
			e.fixEntryTheme()
		}
	}
}

func (e *sqlEditor) fixEntryTheme() {
	if e.inputTheme == nil {
		return
	}
	fg := theme.ColorForWidget(theme.ColorNameForeground, e.Entry)
	if fg.(color.NRGBA).A != 0 {
		e.inputTheme.Refresh()
	}
}

func (e *sqlEditor) Stop() {
	if e.stopFixer != nil {
		close(e.stopFixer)
	}
}

type sqlCodeLayout struct {
	topOffset    float32
	bottomOffset float32
	leftInset    float32
	rightInset   float32
}

func (l *sqlCodeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	min := fyne.NewSize(0, 0)
	for _, o := range objects {
		m := o.MinSize()
		min.Width = fyne.Max(min.Width, m.Width)
		min.Height = fyne.Max(min.Height, m.Height)
	}
	return min.Add(fyne.NewSize(l.leftInset+l.rightInset, l.topOffset+l.bottomOffset))
}

func (l *sqlCodeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Move(fyne.NewPos(l.leftInset, l.topOffset))
		o.Resize(fyne.NewSize(
			size.Width-l.leftInset-l.rightInset,
			size.Height-l.topOffset-l.bottomOffset,
		))
	}
}

func (e *sqlEditor) baseTheme() fyne.Theme {
	if e.base != nil {
		return e.base
	}
	if app := fyne.CurrentApp(); app != nil {
		e.base = app.Settings().Theme()
	}
	if e.base == nil {
		e.base = theme.Current()
	}
	return e.base
}

func (e *sqlEditor) Refresh() {
	e.Entry.Refresh()
	e.view.Refresh()
	e.fixEntryTheme()
}

func (e *sqlEditor) SetText(text string) {
	e.Entry.SetText(text)
	e.refreshView()
}

func (e *sqlEditor) SetHintSources(cols, tbls func() []string) {
	e.columnsHint = cols
	e.tablesHint = tbls
}

func (e *sqlEditor) SetHighlight(on bool) {
	e.highlight = on
	e.refreshView()
	e.Refresh()
}

func (e *sqlEditor) HighlightEnabled() bool { return e.highlight }

func (e *sqlEditor) refreshView() {
	text := e.Entry.Text
	e.view.SetText(text)
	if !e.highlight {
		return
	}
	if strings.Count(text, "\n")+1 > sqlEditorMaxLines {
		return
	}
	toks := tokenizeSQL(text)
	if len(toks) > sqlEditorMaxTokens {
		return
	}
	e.applyHighlight(toks)
}

func (e *sqlEditor) getEntryRichText() *widget.RichText {
	v := reflect.ValueOf(e.Entry).Elem()
	f := v.FieldByName("text")
	if !f.IsValid() {
		return nil
	}
	if f.Kind() == reflect.Struct {
		f = reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
	}
	if rt, ok := f.Addr().Interface().(*widget.RichText); ok {
		return rt
	}
	return nil
}

func (e *sqlEditor) applyHighlight(toks []sqlToken) {
	rowStarts := make([]int, 0, 64)
	rowStarts = append(rowStarts, 0)
	chars := []rune(e.view.Text())
	for i, c := range chars {
		if c == '\n' {
			rowStarts = append(rowStarts, i+1)
		}
	}
	for _, tok := range toks {
		style := sqlGridStyle(tok.Kind)
		if style == nil {
			continue
		}
		start := tok.start
		stop := tok.end
		if start >= len(chars) {
			break
		}
		if stop > len(chars) {
			stop = len(chars)
		}
		if stop <= start {
			continue
		}
		startRow := rowOf(rowStarts, start)
		endRow := rowOf(rowStarts, stop-1)
		startCol := start - rowStarts[startRow]
		endCol := (stop - 1) - rowStarts[endRow]
		if startRow == endRow && startCol > endCol {
			continue
		}
		e.view.SetStyleRange(startRow, startCol, endRow, endCol, style)
	}
	e.view.Refresh()
}

func rowOf(rowStarts []int, pos int) int {
	lo, hi := 0, len(rowStarts)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if rowStarts[mid] <= pos {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

func (e *sqlEditor) FocusGained() {
	e.focused = true
	e.Entry.FocusGained()
}

func (e *sqlEditor) FocusLost() {
	e.focused = false
	e.hideCompletion()
	e.Entry.FocusLost()
}

func (e *sqlEditor) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyTab && e.completionShowing() {
		e.insertCompletion(0)
		return
	}
	if key.Name == fyne.KeyTab && e.highlight {
		e.TriggerCompletion()
		return
	}
	if key.Name != fyne.KeyTab {
		e.hideCompletion()
	}
	e.Entry.TypedKey(key)
}

func (e *sqlEditor) TypedRune(r rune) {
	e.Entry.TypedRune(r)
	if r == ' ' || !isCompletionRune(r) {
		e.hideCompletion()
		return
	}
	if e.highlight {
		e.TriggerCompletion()
	}
}

func (e *sqlEditor) TriggerCompletion() {
	if !e.focused {
		return
	}
	chars := []rune(e.Text)
	cursor := e.Entry.CursorTextOffset()
	if cursor < 0 || cursor > len(chars) {
		return
	}
	prefix := wordPrefixAt(chars, cursor)
	var columns, tables []string
	if e.columnsHint != nil {
		columns = e.columnsHint()
	}
	if e.tablesHint != nil {
		tables = e.tablesHint()
	}
	items := sqlCompletionCandidates(prefix, columns, tables)
	if len(items) == 0 {
		e.hideCompletion()
		return
	}
	e.showCompletion(items)
}

func wordPrefixAt(chars []rune, cursor int) string {
	if cursor > len(chars) {
		cursor = len(chars)
	}
	start := cursor
	for start > 0 && isCompletionRune(chars[start-1]) {
		start--
	}
	return string(chars[start:cursor])
}

func isCompletionRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		return true
	}
	return false
}

func (e *sqlEditor) completionShowing() bool { return e.popup != nil }

func (e *sqlEditor) hideCompletion() {
	if e.popup == nil {
		return
	}
	e.popup.Hide()
	e.popup = nil
	e.popupList = nil
	e.items = nil
}

func (e *sqlEditor) showCompletion(items []completionItem) {
	e.hideCompletion()
	e.items = items
	e.popupList = widget.NewList(
		func() int { return len(e.items) },
		func() fyne.CanvasObject {
			name := widget.NewLabel("")
			name.TextStyle = fyne.TextStyle{Monospace: true}
			kind := widget.NewLabel("")
			kind.TextStyle = fyne.TextStyle{Italic: true}
			kind.Alignment = fyne.TextAlignTrailing
			return container.NewBorder(nil, nil, nil, kind, name)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(e.items) {
				return
			}
			box := obj.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(e.items[id].Label)
			box.Objects[1].(*widget.Label).SetText(e.items[id].Detail)
		},
	)
	e.popupList.OnSelected = func(id widget.ListItemID) {
		e.insertCompletion(id)
	}
	limit := len(e.items)
	if limit > 9 {
		limit = 9
	}
	size := fyne.NewSize(320, float32(limit)*32+theme.Padding()*2)
	e.popupList.Resize(size)
	canvas := fyne.CurrentApp().Driver().CanvasForObject(e.Entry)
	if canvas == nil {
		return
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(e.Entry)
	e.popup = widget.NewPopUp(e.popupList, canvas)
	e.popup.Resize(size)
	e.popup.ShowAtPosition(fyne.NewPos(pos.X+theme.Padding()*4, pos.Y+theme.Padding()*6))
}

func (e *sqlEditor) insertCompletion(id widget.ListItemID) {
	if id < 0 || id >= len(e.items) {
		e.hideCompletion()
		return
	}
	word := []rune(e.items[id].Label)
	chars := []rune(e.Text)
	cursor := e.Entry.CursorTextOffset()
	if cursor < 0 || cursor > len(chars) {
		e.hideCompletion()
		return
	}
	prefix := wordPrefixAt(chars, cursor)
	start := cursor - len([]rune(prefix))
	newChars := make([]rune, 0, len(chars)+len(word))
	newChars = append(newChars, chars[:start]...)
	pos := len(newChars) + len(word)
	newChars = append(newChars, word...)
	newChars = append(newChars, chars[cursor:]...)

	e.hideCompletion()
	e.Entry.SetText(string(newChars))
	row, col := sqlRowColFromTextPos(newChars, pos)
	e.Entry.CursorRow = row
	e.Entry.CursorColumn = col
	e.refreshView()
	e.Refresh()
}

func sqlRowColFromTextPos(chars []rune, pos int) (row, col int) {
	if pos < 0 {
		pos = 0
	}
	if pos > len(chars) {
		pos = len(chars)
	}
	lineStart := 0
	for i := 0; i < pos; i++ {
		if chars[i] == '\n' {
			row++
			lineStart = i + 1
		}
	}
	return row, pos - lineStart
}