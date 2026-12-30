package fyneapp

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2/canvas"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

func TestParseHexColor(t *testing.T) {
	cases := []struct {
		名称     string
		input  string
		wantOK bool
		rgb    [3]uint8
	}{
		{"带井号", "#D93025", true, [3]uint8{0xD9, 0x30, 0x25}},
		{"不带井号", "2EA043", true, [3]uint8{0x2E, 0xA0, 0x43}},
		{"小写", "#d93025", true, [3]uint8{0xD9, 0x30, 0x25}},
		{"两侧空白", "  #1A73E8  ", true, [3]uint8{0x1A, 0x73, 0xE8}},
		{"空串", "", false, [3]uint8{}},
		{"长度不足", "#ABC", false, [3]uint8{}},
		{"长度超长", "#1234567", false, [3]uint8{}},
		{"含非法字符", "#GGGGGG", false, [3]uint8{}},
	}
	for _, c := range cases {
		t.Run(c.名称, func(t *testing.T) {
			got, ok := parseHexColor(c.input)
			if ok != c.wantOK {
				t.Fatalf("ok = %v, want %v", ok, c.wantOK)
			}
			if !ok {
				return
			}
			n := color.NRGBAModel.Convert(got).(color.NRGBA)
			if [3]uint8{n.R, n.G, n.B} != c.rgb || n.A != 0xFF {
				t.Fatalf("rgb = %v, want %v (alpha 0xFF)", n, c.rgb)
			}
		})
	}
}

func TestNormalizePaletteHex(t *testing.T) {
	cases := []struct {
		名称    string
		input string
		期望    string
	}{
		{"空值视为无", "", ""},
		{"预设色小写归一", "#d93025", "#D93025"},
		{"预设色去空白", "  #2ea043 ", "#2EA043"},
		{"非预设合法色大写归一", "#abcdef", "#ABCDEF"},
		{"非法色丢弃", "xyz", ""},
		{"非法长度丢弃", "#12345", ""},
	}
	for _, c := range cases {
		t.Run(c.名称, func(t *testing.T) {
			if got := normalizePaletteHex(c.input); got != c.期望 {
				t.Fatalf("normalizePaletteHex(%q) = %q, want %q", c.input, got, c.期望)
			}
		})
	}
}

func TestPaletteLabelAndByLabel(t *testing.T) {
	if got := paletteLabel(""); got != connPalette[0].Label {
		t.Fatalf("空色值应返回首项「无」，实际 %q", got)
	}
	if got := paletteLabel("#2ea043"); got != "绿 · 测试" {
		t.Fatalf("已知色值应返回显示名，实际 %q", got)
	}
	if got := paletteLabel("#ABCDEF"); got != "#ABCDEF" {
		t.Fatalf("未知色值应原样返回，实际 %q", got)
	}
	for _, c := range connPalette {
		if got := paletteByLabel(c.Label); got != c.Hex {
			t.Fatalf("paletteByLabel(%q) = %q, want %q", c.Label, got, c.Hex)
		}
	}
	if got := paletteByLabel("不存在的名字"); got != "" {
		t.Fatalf("未知显示名应返回空，实际 %q", got)
	}
}

func TestPaletteLabelsMatchesPalette(t *testing.T) {
	labels := paletteLabels()
	if len(labels) != len(connPalette) {
		t.Fatalf("labels 数量 = %d, want %d", len(labels), len(connPalette))
	}
	if labels[0] != "无" {
		t.Fatalf("首项应为「无」，实际 %q", labels[0])
	}
}

func TestConnColorHexInheritance(t *testing.T) {
	cases := []struct {
		名称      string
		conns   []config.Connection
		folders []config.Folder
		connID  string
		期望      string
	}{
		{
			名称:      "连接自身颜色优先",
			conns:   []config.Connection{{ID: "c1", FolderID: "f1", Color: "#1A73E8"}},
			folders: []config.Folder{{ID: "f1", Color: "#D93025"}},
			connID:  "c1",
			期望:      "#1A73E8",
		},
		{
			名称:      "连接未设色继承分组",
			conns:   []config.Connection{{ID: "c1", FolderID: "f1"}},
			folders: []config.Folder{{ID: "f1", Color: "#2EA043"}},
			connID:  "c1",
			期望:      "#2EA043",
		},
		{
			名称:      "根级连接无分组色",
			conns:   []config.Connection{{ID: "c1"}},
			folders: []config.Folder{{ID: "f1", Color: "#2EA043"}},
			connID:  "c1",
			期望:      "",
		},
		{
			名称:      "分组不存在",
			conns:   []config.Connection{{ID: "c1", FolderID: "missing"}},
			folders: []config.Folder{{ID: "f1", Color: "#2EA043"}},
			connID:  "c1",
			期望:      "",
		},
		{
			名称:      "连接不存在",
			conns:   []config.Connection{{ID: "c1", Color: "#1A73E8"}},
			folders: nil,
			connID:  "unknown",
			期望:      "",
		},
		{
			名称:      "分组存在但未设色",
			conns:   []config.Connection{{ID: "c1", FolderID: "f1"}},
			folders: []config.Folder{{ID: "f1", Name: "空色"}},
			connID:  "c1",
			期望:      "",
		},
	}
	for _, c := range cases {
		t.Run(c.名称, func(t *testing.T) {
			mw := &MainWindow{connections: c.conns, folders: c.folders}
			if got := mw.connColorHex(c.connID); got != c.期望 {
				t.Fatalf("connColorHex(%q) = %q, want %q", c.connID, got, c.期望)
			}
		})
	}
}

func TestFolderColorHex(t *testing.T) {
	mw := &MainWindow{folders: []config.Folder{{ID: "f1", Color: "#8430CE"}, {ID: "f2"}}}
	if got := mw.folderColorHex("f1"); got != "#8430CE" {
		t.Fatalf("folderColorHex(f1) = %q, want #8430CE", got)
	}
	if got := mw.folderColorHex("f2"); got != "" {
		t.Fatalf("未设色分组应返回空，实际 %q", got)
	}
	if got := mw.folderColorHex("missing"); got != "" {
		t.Fatalf("不存在分组应返回空，实际 %q", got)
	}
}

func TestBlendOnSurface(t *testing.T) {
	if got := blendOnSurface(nil, 0x26); got != nil {
		t.Fatalf("nil 色应返回 nil，实际 %v", got)
	}
	mark := color.NRGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0xFF}
	got := color.NRGBAModel.Convert(blendOnSurface(mark, 0xFF)).(color.NRGBA)
	if got.R != 0xFF || got.G != 0x00 || got.B != 0x00 {
		t.Fatalf("alpha=0xFF 应得到原色，实际 %v", got)
	}
	if got.A != 0xFF {
		t.Fatalf("混合结果应为不透明，实际 alpha=%d", got.A)
	}
	partial := color.NRGBAModel.Convert(blendOnSurface(mark, 0x26)).(color.NRGBA)
	if partial.G == 0x00 || partial.B == 0x00 {
		t.Fatalf("低 alpha 混合后应向背景靠拢（非纯红），实际 %v", partial)
	}
}

func TestColorBandSet(t *testing.T) {
	cb := newColorBand()
	if _, ok := cb.Object().(*canvas.Rectangle); !ok {
		t.Fatalf("Object() 应返回 *canvas.Rectangle")
	}
	mark := color.NRGBA{R: 0x2E, G: 0xA0, B: 0x43, A: 0xFF}
	cb.Set(mark)
	if cb.rect.FillColor != color.Color(mark) {
		t.Fatalf("Set 后应为标识色，实际 %v", cb.rect.FillColor)
	}
	cb.Set(nil)
	if cb.rect.FillColor != color.Color(color.Transparent) {
		t.Fatalf("Set(nil) 后应为透明，实际 %v", cb.rect.FillColor)
	}
}

func TestColorCard(t *testing.T) {
	obj := canvas.NewRectangle(color.Transparent)
	bg, box := colorCard(obj)
	if bg.StrokeWidth != 1 {
		t.Fatalf("默认描边宽度应为 1，实际 %v", bg.StrokeWidth)
	}
	if len(box.Objects) != 2 {
		t.Fatalf("卡片应为「底 + 内容」两层，实际 %d 层", len(box.Objects))
	}
}
