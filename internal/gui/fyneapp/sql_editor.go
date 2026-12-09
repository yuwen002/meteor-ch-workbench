package fyneapp

import (
	"image/color"
	"reflect"
	"sort"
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
	scroll     *container.Scroll // 外层统一滚动容器（Entry 与着色层共享）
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

	// 多光标模拟：Fyne Entry 不支持原生多光标，这里保存额外光标的 rune 偏移，
	// 输入字符时在所有光标位置同步插入。Ctrl+D 添加，Esc 取消。
	extraCursors []int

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
	e.scroll = container.NewScroll(content)

	e.stopFixer = make(chan struct{})
	go e.themeFixerLoop()

	return e.scroll
}

// ScrollOffset 返回编辑器当前滚动位置。
func (e *sqlEditor) ScrollOffset() fyne.Position {
	if e.scroll == nil {
		return fyne.Position{}
	}
	return e.scroll.Offset
}

// SetScrollOffset 恢复编辑器滚动位置。
func (e *sqlEditor) SetScrollOffset(pos fyne.Position) {
	if e.scroll == nil {
		return
	}
	e.scroll.ScrollToOffset(pos)
}

// CursorOffset 返回光标在文本中的 rune 偏移。
func (e *sqlEditor) CursorOffset() int {
	return e.Entry.CursorTextOffset()
}

// SetCursorOffset 恢复光标位置。Fyne 没有公开的 setter，直接设置公开字段并
// 同步内部 selectable 状态，避免光标渲染与输入锚点错位。
func (e *sqlEditor) SetCursorOffset(offset int) {
	text := []rune(e.Entry.Text)
	if offset < 0 {
		offset = 0
	}
	if offset > len(text) {
		offset = len(text)
	}
	row, col := 0, 0
	for i := 0; i < offset; i++ {
		if text[i] == '\n' {
			row++
			col = 0
		} else {
			col++
		}
	}
	e.Entry.CursorRow, e.Entry.CursorColumn = row, col
	syncEntrySelectable(e.Entry, row, col)
	e.Entry.Refresh()
}

// syncEntrySelectable 把光标/选区锚点同步到 Entry 内部 selectable。
// Fyne 的 Entry 只暴露 CursorRow/CursorColumn，改变它们不会自动刷新内部选区。
func syncEntrySelectable(entry *widget.Entry, row, col int) {
	if entry == nil {
		return
	}
	v := reflect.ValueOf(entry).Elem().FieldByName("sel")
	if !v.IsValid() || v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	sel := reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem().Elem()
	for name, val := range map[string]int{
		"cursorRow": row, "cursorColumn": col,
		"selectRow": row, "selectColumn": col,
	} {
		f := sel.FieldByName(name)
		if !f.IsValid() {
			continue
		}
		reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().SetInt(int64(val))
	}
}

// AddCursorHere 在当前光标处添加一个额外光标（Ctrl+D）。
func (e *sqlEditor) AddCursorHere() {
	pos := e.Entry.CursorTextOffset()
	for _, p := range e.extraCursors {
		if p == pos {
			return
		}
	}
	e.extraCursors = append(e.extraCursors, pos)
	sort.Ints(e.extraCursors)
	e.refreshView() // 重新着色以显示光标标记
}

// ClearCursors 取消所有额外光标（Esc 或方向键）。
func (e *sqlEditor) ClearCursors() {
	if len(e.extraCursors) == 0 {
		return
	}
	e.extraCursors = nil
	e.refreshView()
}

// MultiCursorCount 返回额外光标数量。
func (e *sqlEditor) MultiCursorCount() int { return len(e.extraCursors) }

type cursorMark struct {
	pos   int
	extra bool
}

func (e *sqlEditor) allCursorMarks() []cursorMark {
	marks := []cursorMark{{pos: e.Entry.CursorTextOffset()}}
	for _, p := range e.extraCursors {
		marks = append(marks, cursorMark{pos: p, extra: true})
	}
	sort.Slice(marks, func(i, j int) bool { return marks[i].pos < marks[j].pos })
	return marks
}

// insertAtAllCursors 在所有光标位置同步插入字符。
func (e *sqlEditor) insertAtAllCursors(r rune) {
	marks := e.allCursorMarks()
	runes := []rune(e.Entry.Text)
	var out strings.Builder
	last := 0
	newMain := 0
	newExtra := make([]int, 0, len(e.extraCursors))
	for i, m := range marks {
		if m.pos < last || m.pos > len(runes) {
			continue
		}
		out.WriteString(string(runes[last:m.pos]))
		out.WriteRune(r)
		last = m.pos
		newPos := m.pos + i + 1 // 该光标之前的 i 次插入各使其右移 1
		if m.extra {
			newExtra = append(newExtra, newPos)
		} else {
			newMain = newPos
		}
	}
	out.WriteString(string(runes[last:]))
	e.Entry.SetText(out.String())
	e.SetCursorOffset(newMain)
	e.extraCursors = newExtra
}

// deleteAtAllCursors 在所有光标位置同步退格删除。
func (e *sqlEditor) deleteAtAllCursors() {
	marks := e.allCursorMarks()
	runes := []rune(e.Entry.Text)
	type deletion struct {
		start, end int
		mark       cursorMark
	}
	var dels []deletion
	lastEnd := -1
	for _, m := range marks {
		if m.pos <= 0 || m.pos > len(runes) || m.pos-1 < lastEnd {
			continue
		}
		dels = append(dels, deletion{start: m.pos - 1, end: m.pos, mark: m})
		lastEnd = m.pos
	}
	if len(dels) == 0 {
		return
	}
	var out strings.Builder
	last := 0
	newMain := 0
	newExtra := make([]int, 0, len(e.extraCursors))
	for i, d := range dels {
		out.WriteString(string(runes[last:d.start]))
		last = d.end
		newPos := d.mark.pos - i - 1 // 该光标之前的 i 次删除各使其左移 1
		if d.mark.extra {
			newExtra = append(newExtra, newPos)
		} else {
			newMain = newPos
		}
	}
	out.WriteString(string(runes[last:]))
	e.Entry.SetText(out.String())
	e.SetCursorOffset(newMain)
	e.extraCursors = newExtra
}

func (e *sqlEditor) themeFixerLoop() {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-e.stopFixer:
			return
		case <-t.C:
			fyne.Do(e.fixEntryTheme)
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

// SelectedSQL 返回当前选中的文本（无选中时返回空串）。
func (e *sqlEditor) SelectedSQL() string {
	return strings.TrimSpace(e.Entry.SelectedText())
}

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
	// 额外光标位置用高亮底色标记，让多光标可见
	if len(e.extraCursors) > 0 {
		markStyle := &widget.CustomTextGridStyle{BGColor: color.NRGBA{R: 70, G: 150, B: 255, A: 150}}
		for _, pos := range e.extraCursors {
			if pos < 0 || pos >= len(chars) {
				continue
			}
			r := rowOf(rowStarts, pos)
			c := pos - rowStarts[r]
			e.view.SetStyle(r, c, markStyle)
		}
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
	if e.MultiCursorCount() > 0 {
		switch key.Name {
		case fyne.KeyBackspace:
			e.deleteAtAllCursors()
			return
		case fyne.KeyLeft, fyne.KeyRight, fyne.KeyUp, fyne.KeyDown,
			fyne.KeyHome, fyne.KeyEnd, fyne.KeyPageUp, fyne.KeyPageDown:
			e.ClearCursors() // 导航即退出多光标模式
		}
	}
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
	if e.MultiCursorCount() > 0 {
		e.insertAtAllCursors(r)
		e.hideCompletion()
		return
	}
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
	ctx := sqlCompletionContextAt(chars, cursor)
	if ctx == completionNone {
		e.hideCompletion()
		return
	}
	var columns, tables []string
	if e.columnsHint != nil {
		columns = e.columnsHint()
	}
	if e.tablesHint != nil {
		tables = e.tablesHint()
	}
	items := contextualCompletionCandidates(prefix, ctx, columns, tables)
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
	size := fyne.NewSize(320, float32(limit)*32+theme.Padding()*6)
	e.popupList.Resize(size)
	canvas := fyne.CurrentApp().Driver().CanvasForObject(e.Entry)
	if canvas == nil {
		return
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(e.Entry)
	popupContent := container.NewBorder(newCompletionDragHandle(e), nil, nil, nil, e.popupList)
	e.popup = widget.NewPopUp(popupContent, canvas)
	e.popup.Resize(size)
	e.popup.ShowAtPosition(fyne.NewPos(pos.X+theme.Padding()*4, pos.Y+theme.Padding()*6))
}

func (e *sqlEditor) insertCompletion(id widget.ListItemID) {
	if id < 0 || id >= len(e.items) {
		e.hideCompletion()
		return
	}
	insert := e.items[id].InsertText
	if insert == "" {
		insert = e.items[id].Label
	}
	word := []rune(insert)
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
	syncEntrySelectable(e.Entry, row, col)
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
