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

	view       *widget.RichText  // 着色层：与 Entry 内部同款 RichText，段间用真实字宽，避免 TextGrid 取整导致的累积错位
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

	OnContentChanged func(text string) // 外部钩子：文本变化时调用（用于同步标签标题等）

	suppressContentHook bool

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
	e.Entry.OnChanged = func(text string) {
		e.refreshView()
		e.fixEntryTheme()
		if e.OnContentChanged != nil && !e.suppressContentHook {
			e.OnContentChanged(text)
		}
	}
	e.view = widget.NewRichText()
	e.view.Scroll = fyne.ScrollNone
	e.view.Wrapping = fyne.TextWrapOff
	// 首次着色延迟到 EditorObject 包裹主题之后，避免用全局主题解析自定义色名。
	return e
}

func (e *sqlEditor) EditorObject() fyne.CanvasObject {
	base := e.baseTheme()
	e.entryTheme = transparentEntryTheme{Theme: base}

	// 着色层与 Entry 都用 RichText 渲染，二者自带相同的 innerPadding（约 8px），
	// 段间也走同一套真实字宽算法，因此不再额外加偏移即可像素级重合。
	// 这从根源消除了旧 TextGrid 把字宽取整（8.42→8）导致的水平累积错位。
	e.codeTheme = container.NewThemeOverride(
		e.view,
		transparentHighlightTheme{Theme: base},
	)
	e.inputTheme = container.NewThemeOverride(e.Entry, e.entryTheme)

	// 主题包裹完成后再做首次着色，确保自定义色名由透明主题解析。
	e.refreshView()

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
	e.refreshView() // 位置已更新，重绘多光标高亮（SetText 触发的刷新用的是旧位置）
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
	e.refreshView() // 位置已更新，重绘多光标高亮（SetText 触发的刷新用的是旧位置）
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
	// 着色层的自定义色名段同样可能被主题系统重置为默认前景色，定期刷新恢复语法高亮。
	if e.codeTheme != nil {
		e.codeTheme.Refresh()
	}
}

func (e *sqlEditor) Stop() {
	if e.stopFixer != nil {
		close(e.stopFixer)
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
	e.suppressContentHook = true
	e.Entry.SetText(text)
	e.suppressContentHook = false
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
	if !e.highlight || text == "" {
		e.view.Segments = []widget.RichTextSegment{
			&widget.TextSegment{Text: text, Style: sqlPlainSegmentStyle()},
		}
		e.view.Refresh()
		return
	}
	if strings.Count(text, "\n")+1 > sqlEditorMaxLines {
		e.view.Segments = []widget.RichTextSegment{
			&widget.TextSegment{Text: text, Style: sqlPlainSegmentStyle()},
		}
		e.view.Refresh()
		return
	}
	toks := tokenizeSQL(text)
	if len(toks) > sqlEditorMaxTokens {
		e.view.Segments = []widget.RichTextSegment{
			&widget.TextSegment{Text: text, Style: sqlPlainSegmentStyle()},
		}
		e.view.Refresh()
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

// applyHighlight 按 token 把文本切成 RichText 段，每段套用对应颜色。
// 段间由 RichText 用真实字宽推进，与 Entry 内部布局一致，光标不再累积错位。
// 额外光标所在字符单独切成 inline-code 段，借其背景矩形显示高亮底色。
func (e *sqlEditor) applyHighlight(toks []sqlToken) {
	text := []rune(e.Entry.Text)
	n := len(text)

	// 逐 rune 记录语法着色样式与普通样式；token 已覆盖全部字符（含空白走 sqlTokPlain）。
	plainStyle := sqlPlainSegmentStyle()
	styles := make([]widget.RichTextStyle, n)
	for i := range styles {
		styles[i] = plainStyle
	}
	for _, tok := range toks {
		if tok.start < 0 || tok.start > n {
			continue
		}
		stop := tok.end
		if stop > n {
			stop = n
		}
		style := sqlTokenSegmentStyle(tok.Kind)
		for i := tok.start; i < stop; i++ {
			styles[i] = style
		}
	}

	// 额外光标位置集合。
	cursorAt := make(map[int]bool, len(e.extraCursors))
	for _, p := range e.extraCursors {
		if p >= 0 && p < n {
			cursorAt[p] = true
		}
	}

	// 按「样式 + 是否多光标」合并连续 rune 成段，减少段数并保持文本完整。
	segments := make([]widget.RichTextSegment, 0, len(toks)*2+len(e.extraCursors)+1)
	appendSeg := func(start, stop int, marked bool) {
		if stop <= start {
			return
		}
		style := styles[start]
		if marked {
			style = sqlCursorSegmentStyle(style)
		}
		segments = append(segments, &widget.TextSegment{
			Text:  string(text[start:stop]),
			Style: style,
		})
	}
	start := 0
	marked := cursorAt[0]
	for i := 1; i <= n; i++ {
		nextMarked := i < n && cursorAt[i]
		if i == n || nextMarked != marked || (i < n && styles[i] != styles[start]) {
			appendSeg(start, i, marked)
			start = i
			marked = nextMarked
		}
	}
	if n == 0 {
		appendSeg(0, 0, false)
	}
	if len(segments) == 0 {
		segments = append(segments, &widget.TextSegment{
			Text:  string(text),
			Style: plainStyle,
		})
	}
	e.view.Segments = segments
	e.view.Refresh()
}

func sqlPlainSegmentStyle() widget.RichTextStyle {
	style := widget.RichTextStyleInline
	style.TextStyle = fyne.TextStyle{Monospace: true}
	style.ColorName = "" // 使用默认前景色
	return style
}

func sqlTokenSegmentStyle(kind sqlTokenKind) widget.RichTextStyle {
	style := sqlPlainSegmentStyle()
	if name := sqlKindColorName(kind); name != "" {
		style.ColorName = name
	}
	return style
}

// sqlCursorSegmentStyle 基于 Fyne inline-code 段（会绘制紧贴文字的背景矩形），
// 保留原语法着色与等宽字体；底色由 transparentHighlightTheme 的
// ColorNameInputBackground 提供（多光标半透明蓝）。codeInline 是 Fyne 私有字段，
// 直接复制导出的 RichTextStyleCodeInline 变量即可带上该标记。
func sqlCursorSegmentStyle(base widget.RichTextStyle) widget.RichTextStyle {
	style := widget.RichTextStyleCodeInline // 携带 codeInline=true
	style.ColorName = base.ColorName
	style.TextStyle = fyne.TextStyle{Monospace: true}
	style.SizeName = base.SizeName
	return style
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