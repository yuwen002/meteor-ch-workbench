package fyneapp

import (
	"fmt"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestThemeOverrideReachesEntryRichText(t *testing.T) {
	_ = test.NewApp()
	w := test.NewWindow(nil)
	defer w.Close()

	e := widget.NewMultiLineEntry()
	e.Text = "hello"

	th := transparentEntryTheme{Theme: theme.Current()}
	overridden := container.NewThemeOverride(e, th)
	w.SetContent(overridden)
	e.Resize(fyne.NewSize(300, 100))
	e.Refresh()

	fmt.Println("=== Recursive walk ===")
	walkObjects(e, 0)
}

func walkObjects(obj fyne.CanvasObject, depth int) {
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	fmt.Printf("%s[%d] %T Theme=%v Size=%v\n", indent, depth, obj, theme.CurrentForWidget(obj), obj.Size())
	if rt, ok := obj.(*widget.RichText); ok {
		fg := theme.ColorForWidget(theme.ColorNameForeground, rt)
		fmt.Printf("%s  >>> RichText Foreground = %v (alpha=%d)\n", indent, fg, fg.(color.NRGBA).A)
	}
	if w, ok := obj.(fyne.Widget); ok {
		r := test.WidgetRenderer(w)
		if r != nil {
			for _, o := range r.Objects() {
				walkObjects(o, depth+1)
			}
		}
	}
}
