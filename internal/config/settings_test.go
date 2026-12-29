package config

import (
	"path/filepath"
	"testing"
)

func TestSettingsManager_LastSaveDirRoundTrip(t *testing.T) {
	dir := t.TempDir()
	mgr := NewSettingsManager(dir)

	saved := SettingsFile{
		QueryRowLimit:   1000,
		Language:        "zh",
		RefreshInterval: 30,
		LastSaveDir:     filepath.Join(dir, "sql"),
	}
	if err := mgr.Save(saved); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	loaded, err := mgr.Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if loaded.LastSaveDir != saved.LastSaveDir {
		t.Fatalf("LastSaveDir 往返不一致，期望 %q，实际 %q", saved.LastSaveDir, loaded.LastSaveDir)
	}

	reloaded := NewSettingsManager(dir)
	loaded2, err := reloaded.Load()
	if err != nil {
		t.Fatalf("重新加载失败: %v", err)
	}
	if loaded2.LastSaveDir != saved.LastSaveDir {
		t.Fatalf("落盘后重新读取不一致，期望 %q，实际 %q", saved.LastSaveDir, loaded2.LastSaveDir)
	}
}

func TestSettingsManager_LastSaveDirDefaultEmpty(t *testing.T) {
	mgr := NewSettingsManager(t.TempDir())
	loaded, err := mgr.Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if loaded.LastSaveDir != "" {
		t.Fatalf("首次应无上次保存目录，实际 %q", loaded.LastSaveDir)
	}
}

func TestSettingsManager_LayoutRoundTrip(t *testing.T) {
	dir := t.TempDir()
	mgr := NewSettingsManager(dir)

	saved := SettingsFile{
		QueryRowLimit:  5000,
		SidebarWidth:   256,
		SplitOffset:    0.4,
		ResultColWidth: map[string]float64{"id": 120, "name": 240.5},
	}
	if err := mgr.Save(saved); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	loaded, err := mgr.Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if loaded.SidebarWidth != saved.SidebarWidth {
		t.Fatalf("SidebarWidth 往返不一致，期望 %v，实际 %v", saved.SidebarWidth, loaded.SidebarWidth)
	}
	if loaded.SplitOffset != saved.SplitOffset {
		t.Fatalf("SplitOffset 往返不一致，期望 %v，实际 %v", saved.SplitOffset, loaded.SplitOffset)
	}
	if len(loaded.ResultColWidth) != len(saved.ResultColWidth) {
		t.Fatalf("ResultColWidth 数量不一致，期望 %d，实际 %d", len(saved.ResultColWidth), len(loaded.ResultColWidth))
	}
	for k, v := range saved.ResultColWidth {
		if loaded.ResultColWidth[k] != v {
			t.Fatalf("ResultColWidth[%q] 往返不一致，期望 %v，实际 %v", k, v, loaded.ResultColWidth[k])
		}
	}

	reloaded := NewSettingsManager(dir)
	loaded2, err := reloaded.Load()
	if err != nil {
		t.Fatalf("重新加载失败: %v", err)
	}
	if loaded2.SidebarWidth != saved.SidebarWidth || loaded2.SplitOffset != saved.SplitOffset {
		t.Fatalf("落盘后重新读取布局不一致，期望 %v/%v，实际 %v/%v",
			saved.SidebarWidth, saved.SplitOffset, loaded2.SidebarWidth, loaded2.SplitOffset)
	}
}

func TestNormalizeSidebarWidth(t *testing.T) {
	cases := []struct {
		name string
		in   float64
		want float64
	}{
		{"零值表示自适应", 0, 0},
		{"负值表示自适应", -10, 0},
		{"低于下限截断", 100, SidebarWidthMin},
		{"区间内原样", 260, 260},
		{"高于上限截断", 1000, SidebarWidthMax},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NormalizeSidebarWidth(c.in); got != c.want {
				t.Fatalf("NormalizeSidebarWidth(%v) = %v，期望 %v", c.in, got, c.want)
			}
		})
	}
}

func TestNormalizeSplitOffset(t *testing.T) {
	cases := []struct {
		name string
		in   float64
		want float64
	}{
		{"零值表示自适应", 0, 0},
		{"负值表示自适应", -0.2, 0},
		{"低于下限截断", 0.05, SplitOffsetMin},
		{"区间内原样", 0.55, 0.55},
		{"高于上限截断", 0.95, SplitOffsetMax},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NormalizeSplitOffset(c.in); got != c.want {
				t.Fatalf("NormalizeSplitOffset(%v) = %v，期望 %v", c.in, got, c.want)
			}
		})
	}
}
func TestSettingsManager_WindowStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	mgr := NewSettingsManager(dir)

	saved := SettingsFile{
		QueryRowLimit:    1000,
		WindowMaximized:  true,
		WindowFullscreen: true,
		WindowWidth:      1280,
		WindowHeight:     800,
	}
	if err := mgr.Save(saved); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	reloaded := NewSettingsManager(dir)
	loaded, err := reloaded.Load()
	if err != nil {
		t.Fatalf("重新加载失败: %v", err)
	}
	if !loaded.WindowMaximized {
		t.Fatalf("WindowMaximized 往返不一致，期望 true，实际 false")
	}
	if !loaded.WindowFullscreen {
		t.Fatalf("WindowFullscreen 往返不一致，期望 true，实际 false")
	}
	if loaded.WindowWidth != saved.WindowWidth || loaded.WindowHeight != saved.WindowHeight {
		t.Fatalf("窗口尺寸往返不一致，期望 %v/%v，实际 %v/%v",
			saved.WindowWidth, saved.WindowHeight, loaded.WindowWidth, loaded.WindowHeight)
	}
}

func TestSettingsManager_WindowStateDefault(t *testing.T) {
	loaded, err := NewSettingsManager(t.TempDir()).Load()
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if loaded.WindowMaximized || loaded.WindowFullscreen || loaded.WindowWidth != 0 || loaded.WindowHeight != 0 {
		t.Fatalf("首次应无窗口记忆，实际 maximized=%v fullscreen=%v size=%vx%v",
			loaded.WindowMaximized, loaded.WindowFullscreen, loaded.WindowWidth, loaded.WindowHeight)
	}
}

func TestNormalizeWindowSize(t *testing.T) {
	cases := []struct {
		name         string
		inW, inH     float64
		wantW, wantH float64
	}{
		{"零值表示自适应", 0, 0, 0, 0},
		{"负值表示自适应", -1, -1, 0, 0},
		{"低于下限截断", 100, 100, WindowWidthMin, WindowHeightMin},
		{"区间内原样", 1280, 800, 1280, 800},
		{"高于上限截断", 20000, 20000, WindowWidthMax, WindowHeightMax},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := NormalizeWindowWidth(c.inW); got != c.wantW {
				t.Fatalf("NormalizeWindowWidth(%v) = %v，期望 %v", c.inW, got, c.wantW)
			}
			if got := NormalizeWindowHeight(c.inH); got != c.wantH {
				t.Fatalf("NormalizeWindowHeight(%v) = %v，期望 %v", c.inH, got, c.wantH)
			}
		})
	}
}