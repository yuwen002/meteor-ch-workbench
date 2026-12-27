package fyneapp

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func connErrorHint() string {
	return tr("请检查主机、端口、协议、用户名与密码，或确认 ClickHouse 服务已启动。")
}

func connDisplayName(name string) string {
	if name == "" {
		return tr("(未命名)")
	}
	return name
}

// notifyConnError 以模态对话框提醒连接失败。
// 同一轮（同一连接、同一错误原文）只弹一次，避免反复展开树时刷屏；
// 重连 / 断开 / 连接成功会清空去重记录，所以再次点击连接仍会重新提醒。
func (mw *MainWindow) notifyConnError(connID string, err error) {
	key := connID + "\x00" + err.Error()
	if mw.connErrShown == nil {
		mw.connErrShown = make(map[string]bool)
	}
	if mw.connErrShown[key] {
		return
	}
	mw.connErrShown[key] = true
	mw.showConnErrorDialog(connID, err)
}

// resetConnErrorHistory 清空失败提示的去重记录，让下一次失败重新弹出提示。
func (mw *MainWindow) resetConnErrorHistory(connID string) {
	if mw.connErrShown == nil {
		return
	}
	prefix := connID + "\x00"
	for k := range mw.connErrShown {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(mw.connErrShown, k)
		}
	}
}

// showConnErrorDialog 构造并弹出连接失败对话框。
// 顶部用浅红底 + 深红文字突出错误，正文放固定高度的滚动区，避免长 URL 撑破窗口。
func (mw *MainWindow) showConnErrorDialog(connID string, err error) {
	raw := err.Error()

	errColor := color.NRGBA{R: 0xB7, G: 0x1C, B: 0x1C, A: 0xFF}
	errBg := color.NRGBA{R: 0xFD, G: 0xEC, B: 0xEA, A: 0xFF}
	hintColor := color.NRGBA{R: 0x7F, G: 0x1D, B: 0x1D, A: 0xFF}

	titleLbl := widget.NewLabelWithStyle(
		fmt.Sprintf(tr("连接 %q 失败"), connDisplayName(mw.connName(connID))),
		fyne.TextAlignLeading, fyne.TextStyle{Bold: true},
	)
	titleLbl.Wrapping = fyne.TextWrapWord

	banner := container.NewVBox(
		container.NewHBox(
			iconText("✕", errColor, theme.TextSize()+2, true),
			titleLbl,
		),
		newWrappedText(connErrorHint(), hintColor, theme.TextSize(), false, 460),
	)
	bannerBg := canvas.NewRectangle(errBg)
	bannerBg.CornerRadius = theme.InputRadiusSize()
	banner = container.NewStack(bannerBg, container.NewPadded(banner))

	details := widget.NewLabel(raw)
	details.Wrapping = fyne.TextWrapWord
	details.Selectable = true
	detailsScroll := container.NewScroll(details)
	detailsScroll.SetMinSize(fyne.NewSize(0, 96))

	body := container.NewVBox(
		banner,
		detailsScroll,
	)

	width := float32(520)
	if c := mw.window.Canvas(); c != nil && c.Size().Width > 0 {
		if w := c.Size().Width - 80; w < width {
			width = w
		}
		if width < 300 {
			width = 300
		}
	}

	dlg := dialog.NewCustomWithoutButtons(tr("连接失败"), body, mw.window)
	dlg.Resize(fyne.NewSize(width, dlg.MinSize().Height))

	copyBtn := widget.NewButtonWithIcon(tr("复制错误"), theme.ContentCopyIcon(), func() {
		mw.window.Clipboard().SetContent(raw)
		mw.showToast(tr("已复制到剪贴板"))
	})
	closeBtn := widget.NewButtonWithIcon(tr("关闭"), theme.CancelIcon(), func() {
		dlg.Hide()
	})
	closeBtn.Importance = widget.DangerImportance
	dlg.SetButtons([]fyne.CanvasObject{layout.NewSpacer(), copyBtn, closeBtn})

	dlg.Show()
}

// newWrappedText 生成固定颜色的多行文本。
// canvas.Text 不会自动换行，这里按估算的字符宽度手动折行，
// 避免 widget.Label 的 Importance 在浅色主题下把文字渲染得过浅。
func newWrappedText(s string, c color.Color, size float32, bold bool, maxWidth float32) fyne.CanvasObject {
	limit := int(maxWidth / (size * 0.55))
	var lines []string
	var cur []rune
	for _, r := range s {
		cur = append(cur, r)
		if len(cur) >= limit {
			lines = append(lines, string(cur))
			cur = cur[:0]
		}
	}
	if len(cur) > 0 {
		lines = append(lines, string(cur))
	}
	col := container.NewVBox()
	for _, ln := range lines {
		col.Add(iconText(ln, c, size, bold))
	}
	return col
}

// iconText 生成按窗口宽度自动折行的 Canvas 文本，支持固定颜色与加粗。
func iconText(s string, c color.Color, size float32, bold bool) fyne.CanvasObject {
	t := canvas.NewText(s, c)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	return t
}
