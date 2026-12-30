package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

func walkCanvasObjects(o fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	if o == nil {
		return
	}
	visit(o)
	switch v := o.(type) {
	case *fyne.Container:
		for _, child := range v.Objects {
			walkCanvasObjects(child, visit)
		}
	case interface{ CreateRenderer() fyne.WidgetRenderer }:
		for _, child := range v.CreateRenderer().Objects() {
			walkCanvasObjects(child, visit)
		}
	}
}

// TestColorSelectPreservesCustomHex 确保色板外自定义色不会被静默清空。
func TestColorSelectPreservesCustomHex(t *testing.T) {
	_ = test.NewApp()
	for _, tc := range []struct {
		current string
		want    string
	}{
		{"", ""},
		{"#D93025", "#D93025"},
		{"#1A73E8", "#1A73E8"},
		{"#123456", "#123456"},
		{"#d93025", "#D93025"},
	} {
		cs := newColorSelect(tc.current)
		if got := cs.Value(); got != tc.want {
			t.Errorf("newColorSelect(%q).Value() = %q, want %q", tc.current, got, tc.want)
		}
	}
}

// TestEditFolderColorSelection 覆盖「编辑分组 → 点击色块 → 保存」完整链路。
func TestEditFolderColorSelection(t *testing.T) {
	_ = test.NewApp()
	w := test.NewWindow(container.NewVBox())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	folder := config.Folder{ID: "test-folder-color", Name: "测试分组", Color: "#1A73E8"}
	if err := Backend().SaveFolder(folder); err != nil {
		t.Fatal(err)
	}
	defer Backend().DeleteFolder(folder.ID)

	saved := false
	cd := NewConnectionDialog(w, func() { saved = true })
	cd.showEditFolder(folder.ID)
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("未弹出编辑分组对话框")
	}

	var swatches []*colorSwatch
	var saveBtn *widget.Button
	walkCanvasObjects(top, func(o fyne.CanvasObject) {
		if sw, ok := o.(*colorSwatch); ok {
			swatches = append(swatches, sw)
		}
		if b, ok := o.(*widget.Button); ok && b.Text == "保存" {
			saveBtn = b
		}
	})
	if len(swatches) != len(connPalette) {
		t.Fatalf("色块数量 = %d, want %d", len(swatches), len(connPalette))
	}
	if saveBtn == nil {
		t.Fatal("编辑分组对话框未找到保存按钮")
	}
	// 初始应选中「蓝 · 开发」(index 6)
	if !swatches[6].selected {
		t.Fatal("打开编辑分组时当前色块未选中")
	}
	// 点击「红 · 生产」(index 1)
	test.Tap(swatches[1])
	if !swatches[1].selected || swatches[6].selected {
		t.Fatal("点击色块后选中态未切换")
	}
	test.Tap(saveBtn)
	if !saved {
		t.Fatal("保存回调未触发")
	}

	folders, err := Backend().GetFolders()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range folders {
		if f.ID == folder.ID {
			if f.Color != "#D93025" {
				t.Fatalf("保存后分组颜色 = %q, want #D93025", f.Color)
			}
			return
		}
	}
	t.Fatal("保存后未找到测试分组")
}
