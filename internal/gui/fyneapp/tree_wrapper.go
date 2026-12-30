package fyneapp

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// doubleTapInterval 双击判定窗口，两次点击间隔小于它视为双击。
const doubleTapInterval = 350 * time.Millisecond

// isDoubleTapNode 只有表/视图节点采用双击触发查询，其余节点单击即触发。
func isDoubleTapNode(id widget.TreeNodeID) bool {
	kind, _ := parseNodeID(id)
	return kind == "tbl" || kind == "view"
}

type treeNodeWidget struct {
	widget.BaseWidget
	label          *widget.Label
	onRightClick   func(id widget.TreeNodeID, pos fyne.Position)
	onTapped       func(id widget.TreeNodeID)
	onDoubleTapped func(id widget.TreeNodeID)
	onDrop         func(source widget.TreeNodeID, pos fyne.Position)
	onDragMove     func(source widget.TreeNodeID, pos fyne.Position)
	currentID      widget.TreeNodeID
	isBranch       bool
	dragPos        fyne.Position
	dragging       bool
	dragSourceID   widget.TreeNodeID
	selected       bool
	indicator      *canvas.Rectangle
	lastOnDrop     bool
	lastTapID      widget.TreeNodeID
	lastTapTime    time.Time
	dot            *canvas.Circle
	dotVisible     bool
	dotColor       color.Color
	rowColor       color.Color // 连接/分组标识色，渲染为整行淡色底（DBeaver 风格）
}

func newTreeNodeWidget(onRightClick func(widget.TreeNodeID, fyne.Position), onTapped func(widget.TreeNodeID), onDoubleTapped func(widget.TreeNodeID), onDrop func(widget.TreeNodeID, fyne.Position), onDragMove func(widget.TreeNodeID, fyne.Position)) *treeNodeWidget {
	w := &treeNodeWidget{
		label:          widget.NewLabel(""),
		onRightClick:   onRightClick,
		onTapped:       onTapped,
		onDoubleTapped: onDoubleTapped,
		onDrop:         onDrop,
		onDragMove:     onDragMove,
	}
	w.ExtendBaseWidget(w)
	return w
}

func (n *treeNodeWidget) SetText(text string) {
	n.label.SetText(text)
}

// SetStatusDot 设置节点左侧的状态圆点颜色，传 nil 表示隐藏圆点。
// 用真实绘制的圆点而非 emoji，避免内置 emoji 字体缺少字形导致状态不可见。
func (n *treeNodeWidget) SetStatusDot(col color.Color) {
	n.dotVisible = col != nil
	n.dotColor = col
	if n.dot == nil {
		// 渲染器尚未创建（Fyne 懒创建），先记录状态，CreateRenderer 时再落地。
		return
	}
	if col == nil {
		n.dot.Hide()
	} else {
		n.dot.FillColor = col
		n.dot.Show()
	}
	n.Refresh()
}

// SetRowColor 设置整行淡色底的标识色，传 nil 表示不着色。
func (n *treeNodeWidget) SetRowColor(col color.Color) {
	if n.rowColor == col {
		return
	}
	n.rowColor = col
	n.Refresh()
}

func (n *treeNodeWidget) SetNodeID(id widget.TreeNodeID, isBranch bool) {
	if id != n.currentID {
		n.lastTapID = ""
		n.lastTapTime = time.Time{}
	}
	n.currentID = id
	n.isBranch = isBranch
}

func (n *treeNodeWidget) NodeID() widget.TreeNodeID {
	return n.currentID
}

func (n *treeNodeWidget) IsBranch() bool {
	return n.isBranch
}

func (n *treeNodeWidget) SetSelected(sel bool) {
	if n.selected == sel {
		return
	}
	n.selected = sel
	n.Refresh()
}

func (n *treeNodeWidget) SetDropIndicator(top bool) {
	if n.indicator == nil {
		return
	}
	n.lastOnDrop = top
	h := float32(2)
	y := n.Size().Height - h
	if top {
		y = 0
	}
	n.indicator.Move(fyne.NewPos(0, y))
	n.indicator.Resize(fyne.NewSize(n.Size().Width, h))
	n.indicator.Show()
	n.indicator.Refresh()
}

func (n *treeNodeWidget) ClearDropIndicator() {
	if n.indicator == nil {
		return
	}
	n.indicator.Hide()
	n.indicator.Refresh()
}

func (n *treeNodeWidget) IsSelected() bool {
	return n.selected
}

func (n *treeNodeWidget) Tapped(e *fyne.PointEvent) {
	if n.currentID == "" {
		return
	}
	id := n.currentID
	now := time.Now()

	// 双击节点：两击间隔在窗口内则触发双击回调，否则首次点击只做单击动作。
	if isDoubleTapNode(id) {
		if id == n.lastTapID && now.Sub(n.lastTapTime) <= doubleTapInterval {
			n.lastTapID = ""
			n.lastTapTime = time.Time{}
			if n.onDoubleTapped != nil {
				n.onDoubleTapped(id)
			}
			return
		}
		n.lastTapID = id
		n.lastTapTime = now
	}
	if n.onTapped != nil {
		n.onTapped(id)
	}
}

func (n *treeNodeWidget) TappedSecondary(e *fyne.PointEvent) {
	if n.onRightClick != nil && n.currentID != "" {
		n.onRightClick(n.currentID, e.AbsolutePosition)
	}
}

func (n *treeNodeWidget) Dragged(e *fyne.DragEvent) {
	if !n.dragging {
		n.dragging = true
		n.dragSourceID = n.currentID
	}
	n.dragPos = e.AbsolutePosition
	if n.onDragMove != nil && n.dragSourceID != "" {
		n.onDragMove(n.dragSourceID, n.dragPos)
	}
}

func (n *treeNodeWidget) DragEnd() {
	src := n.dragSourceID
	pos := n.dragPos
	n.dragging = false
	n.dragSourceID = ""
	if n.onDrop != nil && src != "" {
		n.onDrop(src, pos)
	}
}

func (n *treeNodeWidget) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	ind := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	ind.Hide()
	n.indicator = ind
	dot := canvas.NewCircle(color.Transparent)
	if n.dotVisible && n.dotColor != nil {
		dot.FillColor = n.dotColor
		dot.Show()
	} else {
		dot.Hide()
	}
	n.dot = dot
	r := &treeNodeRenderer{
		node: n,
		bg:   bg,
		lbl:  n.label,
		ind:  ind,
		dot:  dot,
	}
	r.Refresh()
	return r
}

type treeNodeRenderer struct {
	node *treeNodeWidget
	bg   *canvas.Rectangle
	lbl  *widget.Label
	ind  *canvas.Rectangle
	dot  *canvas.Circle
}

// statusDotSize 状态圆点直径（像素）。
const statusDotSize = float32(9)

func (r *treeNodeRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	pad := theme.Padding()
	x := pad
	if r.dot.Visible() {
		r.dot.Resize(fyne.NewSize(statusDotSize, statusDotSize))
		r.dot.Move(fyne.NewPos(pad, (size.Height-statusDotSize)/2))
		x += statusDotSize + pad
	}
	r.lbl.Move(fyne.NewPos(x, 0))
	r.lbl.Resize(fyne.NewSize(size.Width-x-pad, size.Height))
	if r.ind.Visible() {
		y := size.Height - r.ind.Size().Height
		if r.node.lastOnDrop {
			y = 0
		}
		r.ind.Move(fyne.NewPos(0, y))
		r.ind.Resize(fyne.NewSize(size.Width, r.ind.Size().Height))
	}
}

func (r *treeNodeRenderer) MinSize() fyne.Size {
	m := r.node.label.MinSize()
	if r.dot.Visible() {
		m.Width += statusDotSize + 2*theme.Padding()
		if m.Height < statusDotSize {
			m.Height = statusDotSize
		}
	}
	return m
}

func (r *treeNodeRenderer) Refresh() {
	pad := theme.Padding()
	if r.node.selected {
		r.bg.FillColor = theme.Color(theme.ColorNameSelection)
		r.bg.Show()
	} else if r.node.rowColor != nil {
		r.bg.FillColor = connColorTint(r.node.rowColor)
		r.bg.Show()
	} else {
		r.bg.FillColor = color.Transparent
		r.bg.Hide()
	}
	r.bg.Resize(r.node.Size())
	x := pad
	if r.dot.Visible() {
		r.dot.Resize(fyne.NewSize(statusDotSize, statusDotSize))
		r.dot.Move(fyne.NewPos(pad, (r.node.Size().Height-statusDotSize)/2))
		x += statusDotSize + pad
	}
	r.lbl.Move(fyne.NewPos(x, 0))
	r.lbl.Resize(fyne.NewSize(r.node.Size().Width-x-pad, r.node.Size().Height))
	r.bg.Refresh()
	r.dot.Refresh()
	r.lbl.Refresh()
}

func (r *treeNodeRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.dot, r.lbl, r.ind}
}

func (r *treeNodeRenderer) Destroy() {}

type sidebarScroll struct {
	widget.BaseWidget
	tree         *widget.Tree
	onRightClick func(pos fyne.Position)
}

func newSidebarScroll(tree *widget.Tree, onRightClick func(fyne.Position)) *sidebarScroll {
	s := &sidebarScroll{tree: tree, onRightClick: onRightClick}
	s.ExtendBaseWidget(s)
	return s
}

func (s *sidebarScroll) SetTree(tree *widget.Tree) {
	s.tree = tree
	s.Refresh()
}

func (s *sidebarScroll) TappedSecondary(e *fyne.PointEvent) {
	if s.onRightClick != nil {
		s.onRightClick(e.AbsolutePosition)
	}
}

func (s *sidebarScroll) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarScrollRenderer{w: s}
}

func (s *sidebarScroll) MinSize() fyne.Size {
	ms := s.tree.MinSize()
	if ms.Width < 200 {
		ms.Width = 200
	}
	if ms.Height < 300 {
		ms.Height = 300
	}
	return ms
}

type sidebarScrollRenderer struct {
	w *sidebarScroll
}

func (r *sidebarScrollRenderer) Layout(size fyne.Size) {
	r.w.tree.Resize(size)
}

func (r *sidebarScrollRenderer) MinSize() fyne.Size {
	return r.w.MinSize()
}

func (r *sidebarScrollRenderer) Refresh() {
	r.w.tree.Refresh()
}

func (r *sidebarScrollRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.w.tree}
}

func (r *sidebarScrollRenderer) Destroy() {}
