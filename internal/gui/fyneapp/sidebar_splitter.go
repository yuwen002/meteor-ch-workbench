package fyneapp

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	sidebarSplitterWidth = 6
	sidebarMinWidth      = 140
	sidebarMaxWidth      = 800
)

type sidebarSplitter struct {
	widget.BaseWidget

	owner *MainWindow

	bg     *canvas.Rectangle
	start  float32
	active bool
}

func newSidebarSplitter(owner *MainWindow) *sidebarSplitter {
	s := &sidebarSplitter{owner: owner}
	s.ExtendBaseWidget(s)
	s.bg = canvas.NewRectangle(theme.Color(theme.ColorNameSeparator))
	s.bg.SetMinSize(fyne.NewSize(sidebarSplitterWidth, 1))
	return s
}

func (s *sidebarSplitter) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(s.bg))
}

func (s *sidebarSplitter) Cursor() desktop.Cursor {
	return desktop.HResizeCursor
}

func (s *sidebarSplitter) Dragged(e *fyne.DragEvent) {
	if s.owner == nil || s.owner.sidebarLayout == nil {
		return
	}
	if !s.active {
		s.active = true
		s.start = s.owner.sidebarLayout.width
	}
	width := s.start + e.Dragged.DX
	if width < sidebarMinWidth {
		width = sidebarMinWidth
	}
	if width > sidebarMaxWidth {
		width = sidebarMaxWidth
	}
	s.start = width
	s.owner.sidebarLayout.width = width
	s.owner.userSidebarWidth = float64(width)
	if s.owner.sidebarBox != nil {
		s.owner.sidebarBox.Refresh()
		canvas.Refresh(s.owner.sidebarBox)
	}
}

func (s *sidebarSplitter) DragEnd() {
	s.active = false
	if s.owner != nil && s.owner.sidebarLayout != nil {
		s.owner.userSidebarWidth = float64(s.owner.sidebarLayout.width)
	}
}