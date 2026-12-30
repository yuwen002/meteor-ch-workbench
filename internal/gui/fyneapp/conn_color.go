package fyneapp

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2/theme"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

// colorChoice 是分组/连接颜色选择器的一项：显示名、十六进制值、预览色。
type colorChoice struct {
	Label string
	Hex   string
	Color color.Color
}

// connPalette 是分组与连接可选的预设色板。
// 首项为空值，表示「不设置颜色」；其余覆盖常见环境标识需求（生产红、测试绿、开发蓝等）。
var connPalette = []colorChoice{
	{Label: "无", Hex: ""},
	{Label: "红 · 生产", Hex: "#D93025", Color: color.NRGBA{R: 0xD9, G: 0x30, B: 0x25, A: 0xFF}},
	{Label: "橙", Hex: "#E8710A", Color: color.NRGBA{R: 0xE8, G: 0x71, B: 0x0A, A: 0xFF}},
	{Label: "黄", Hex: "#F29900", Color: color.NRGBA{R: 0xF2, G: 0x99, B: 0x00, A: 0xFF}},
	{Label: "绿 · 测试", Hex: "#2EA043", Color: color.NRGBA{R: 0x2E, G: 0xA0, B: 0x43, A: 0xFF}},
	{Label: "青", Hex: "#00A0A0", Color: color.NRGBA{R: 0x00, G: 0xA0, B: 0xA0, A: 0xFF}},
	{Label: "蓝 · 开发", Hex: "#1A73E8", Color: color.NRGBA{R: 0x1A, G: 0x73, B: 0xE8, A: 0xFF}},
	{Label: "紫", Hex: "#8430CE", Color: color.NRGBA{R: 0x84, G: 0x30, B: 0xCE, A: 0xFF}},
	{Label: "灰", Hex: "#80868B", Color: color.NRGBA{R: 0x80, G: 0x86, B: 0x8B, A: 0xFF}},
}

// parseHexColor 解析 #RRGGBB 或 RRGGBB 形式的颜色，非法返回 ok=false。
func parseHexColor(hex string) (color.Color, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return nil, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return nil, false
	}
	return color.NRGBA{
		R: uint8(v >> 16 & 0xFF),
		G: uint8(v >> 8 & 0xFF),
		B: uint8(v & 0xFF),
		A: 0xFF,
	}, true
}

// normalizePaletteHex 把色值收敛到合法形式；空值或非法值视为「无」。
func normalizePaletteHex(hex string) string {
	hex = strings.TrimSpace(hex)
	if hex == "" {
		return ""
	}
	for _, c := range connPalette {
		if c.Hex != "" && strings.EqualFold(c.Hex, hex) {
			return c.Hex
		}
	}
	if _, ok := parseHexColor(hex); ok {
		return strings.ToUpper("#" + strings.TrimPrefix(hex, "#"))
	}
	return ""
}

// paletteLabel 返回色值对应的显示名，未知色值原样返回十六进制。
func paletteLabel(hex string) string {
	if hex == "" {
		return connPalette[0].Label
	}
	for _, c := range connPalette {
		if c.Hex != "" && strings.EqualFold(c.Hex, hex) {
			return c.Label
		}
	}
	return hex
}

// paletteByLabel 把选择器的显示名反查为色值，找不到返回空。
func paletteByLabel(label string) string {
	for _, c := range connPalette {
		if c.Label == label {
			return c.Hex
		}
	}
	return ""
}

// paletteLabels 返回色板全部显示名，供 widget.Select 使用。
func paletteLabels() []string {
	labels := make([]string, 0, len(connPalette))
	for _, c := range connPalette {
		labels = append(labels, c.Label)
	}
	return labels
}

// connColorHex 返回连接的最终标识色：连接自身颜色优先，为空则继承所属分组。
func (mw *MainWindow) connColorHex(connID string) string {
	var conn *config.Connection
	for i := range mw.connections {
		if mw.connections[i].ID == connID {
			conn = &mw.connections[i]
			break
		}
	}
	if conn == nil {
		return ""
	}
	if conn.Color != "" {
		return conn.Color
	}
	if conn.FolderID == "" {
		return ""
	}
	for i := range mw.folders {
		if mw.folders[i].ID == conn.FolderID {
			return mw.folders[i].Color
		}
	}
	return ""
}

// folderColorHex 返回分组自身的标识色，供侧边栏分组节点着色。
func (mw *MainWindow) folderColorHex(folderID string) string {
	for i := range mw.folders {
		if mw.folders[i].ID == folderID {
			return mw.folders[i].Color
		}
	}
	return ""
}

// DBeaver 风格环境着色的混合强度（相对主题背景）。
// 整行/整块淡色底要能一眼分辨环境，但不能压过文字与表格内容。
const (
	connColorTintAlpha uint8 = 0x38 // 树行、标签栏、连接选择器、状态栏连接块
	connColorTabAlpha  uint8 = 0x55 // 当前选中的编辑器标签
)

// blendOnSurface 把标识色按 alpha 混到主题背景上，得到柔和填充色，
// 避免整块纯色过于刺眼、压过内容。
func blendOnSurface(mark color.Color, alpha uint8) color.Color {
	if mark == nil {
		return nil
	}
	r, g, b, _ := mark.RGBA()
	sr, sg, sb, _ := theme.BackgroundColor().RGBA()
	const max = 0xFFFF
	a := float64(alpha) / 255.0
	blend := func(s, m uint32) uint8 {
		v := (1.0-a)*(float64(s)/max) + a*(float64(m)/max)
		return uint8(v * 255)
	}
	return color.NRGBA{R: blend(sr, r), G: blend(sg, g), B: blend(sb, b), A: 0xFF}
}

// connColorTint 返回标识色对应的淡色底，nil 表示无颜色（调用方按需退回透明）。
func connColorTint(mark color.Color) color.Color {
	if mark == nil {
		return nil
	}
	return blendOnSurface(mark, connColorTintAlpha)
}
