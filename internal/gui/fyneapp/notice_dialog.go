package fyneapp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// noticeTone 决定提示标题的强调色，全部取自主题语义色，不在代码里写死 RGB。
type noticeTone int

const (
	noticeSuccess noticeTone = iota
	noticeInfo
	noticeWarning
)

func noticeAccent(tone noticeTone) color.Color {
	switch tone {
	case noticeSuccess:
		return theme.Color(theme.ColorNameSuccess)
	case noticeWarning:
		return theme.Color(theme.ColorNameWarning)
	default:
		return theme.Color(theme.ColorNamePrimary)
	}
}

// showNotice 弹出一个紧凑提示框，替代 dialog.ShowInformation。
// Fyne 自带 information 对话框固定「大图标 + 标题 + 正文 + 等宽按钮」四宫格：
// 正文只有一行时整块被撑成近似正方形，图标还会与标题重叠，观感很差。
// 这里改为单列紧凑卡片——强调色竖条 + 标题行 + 正文 + 右对齐关闭按钮，宽度随内容而定。
func showNotice(parent fyne.Window, title, message string, tone noticeTone) {
	if parent == nil {
		return
	}
	content, closeBtn := buildNoticeContent(title, message, tone)
	dlg := dialog.NewCustomWithoutButtons(title, content, parent)
	if closeBtn != nil {
		closeBtn.OnTapped = dlg.Hide
	}
	dlg.Resize(noteDialogSize(message, dlg.MinSize().Height))
	dlg.Show()
}

// buildNoticeContent 组装提示内容，并回传关闭按钮以便调用方挂接关闭动作。
func buildNoticeContent(title, message string, tone noticeTone) (fyne.CanvasObject, *widget.Button) {
	accent := canvas.NewRectangle(noticeAccent(tone))
	accent.CornerRadius = theme.Size(theme.SizeNameSelectionRadius)
	accent.SetMinSize(fyne.NewSize(3, 0))

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	msgLabel := widget.NewLabelWithStyle(message, fyne.TextAlignLeading, fyne.TextStyle{})
	msgLabel.Wrapping = fyne.TextWrapWord

	closeBtn := widget.NewButton(tr("好"), nil)
	closeBtn.Importance = widget.LowImportance
	closeBtn.Resize(fyne.NewSize(64, closeBtn.MinSize().Height))

	header := container.NewBorder(nil, nil, nil, closeBtn, titleLabel)
	body := container.NewVBox(header, msgLabel)
	return container.NewBorder(nil, nil, accent, nil, body), closeBtn
}

// noteDialogSize 按正文宽度给出紧凑尺寸：单行文案不再被撑成方块。
func noteDialogSize(message string, height float32) fyne.Size {
	width := fyne.MeasureText(message, theme.TextSize(), fyne.TextStyle{}).Width
	width += 3*theme.Padding() + theme.Size(theme.SizeNameDialogRadius)
	if width < noteDialogMinWidth {
		width = noteDialogMinWidth
	}
	if width > noteDialogMaxWidth {
		width = noteDialogMaxWidth
	}
	if height < noteDialogMinHeight {
		height = noteDialogMinHeight
	}
	return fyne.NewSize(width, height)
}

const (
	noteDialogMinWidth  float32 = 280
	noteDialogMaxWidth  float32 = 460
	noteDialogMinHeight float32 = 96
)
