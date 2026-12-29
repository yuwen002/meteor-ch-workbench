package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2"
)

func TestIsMaximizedSize(t *testing.T) {
	area := fyne.NewSize(1280, 720)
	cases := []struct {
		name string
		size fyne.Size
		want bool
	}{
		{"恰好等于工作区", area, true},
		{"误差内视为铺满", fyne.NewSize(1279, 719), true},
		{"超出工作区也算铺满", fyne.NewSize(1300, 750), true},
		{"明显小于工作区不算", fyne.NewSize(1024, 640), false},
		{"仅宽度铺满不算", fyne.NewSize(1280, 600), false},
		{"零尺寸不算", fyne.Size{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sizeFillsArea(c.size, area); got != c.want {
				t.Fatalf("sizeFillsArea(%v, %v) = %v，期望 %v", c.size, area, got, c.want)
			}
		})
	}
}
