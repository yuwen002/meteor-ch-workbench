// 本文件负责用户偏好设置的持久化：目前只有「查询结果行数上限」一项。
// 读写模式与 HistoryManager / TabsManager 保持一致：内存缓存 + 读写锁 + 全量写回。
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// 行数上限的可选范围。0 表示不限制（慎用，超大结果可能拖垮前端）。
const (
	RowLimitUnlimited = 0
	RowLimitMin       = 100
	RowLimitMax       = 1000000
	// DefaultRowLimit 是未配置时生效的行数上限，与 clickhouse.DefaultQueryRowLimit 保持一致。
	DefaultRowLimit = 50000
)

// SettingsFile 是 settings.json 的完整结构。
type SettingsFile struct {
	QueryRowLimit   int    `json:"query_row_limit"`            // 查询结果行数上限，0 表示不限制
	Language        string `json:"language,omitempty"`         // 界面语言代码（zh / en / 自定义语言包），空表示默认语言
	RefreshInterval int    `json:"refresh_interval,omitempty"` // 定时刷新间隔（秒），0 表示未启用
	LastSaveDir     string `json:"last_save_dir,omitempty"`    // 上次保存 SQL/导出文件的目录，空表示首次使用

	// 布局记忆：侧边栏宽度、编辑器/结果分割比、结果表列宽在退出时保存，重启恢复。
	SidebarWidth   float64            `json:"sidebar_width,omitempty"`     // 侧边栏宽度（像素），0 表示自适应
	SplitOffset    float64            `json:"split_offset,omitempty"`      // 编辑器与结果区上下分割比（0.15~0.85），0 表示自适应
	ResultColWidth map[string]float64 `json:"result_col_widths,omitempty"` // 结果表列宽：列名 → 宽度（像素）

	// 窗口记忆：最大化/全屏状态与还原后的普通窗口尺寸在退出时保存，重启恢复。
	WindowMaximized  bool    `json:"window_maximized,omitempty"`  // 上次退出时是否处于最大化
	WindowFullscreen bool    `json:"window_fullscreen,omitempty"` // 上次退出时是否处于全屏
	WindowWidth      float64 `json:"window_width,omitempty"`      // 普通窗口宽度（像素），0 表示自适应
	WindowHeight     float64 `json:"window_height,omitempty"`     // 普通窗口高度（像素），0 表示自适应
}

// SettingsManager 负责 settings.json 的读写与内存缓存。
type SettingsManager struct {
	mu     sync.RWMutex
	path   string
	data   SettingsFile
	loaded bool
}

// NewSettingsManager 创建设置持久化管理器，复用配置目录。
func NewSettingsManager(configDir string) *SettingsManager {
	return &SettingsManager{
		path: filepath.Join(configDir, "settings.json"),
		data: SettingsFile{QueryRowLimit: DefaultRowLimit},
	}
}

// load 从磁盘读取设置（仅首次调用时真正读盘）。文件不存在时保持默认值。
func (s *SettingsManager) load() error {
	if s.loaded {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.loaded = true
			return nil
		}
		return err
	}
	if len(data) > 0 {
		var sf SettingsFile
		if err := json.Unmarshal(data, &sf); err != nil {
			return err
		}
		s.data = SettingsFile{
			QueryRowLimit:    NormalizeRowLimit(sf.QueryRowLimit),
			Language:         sf.Language,
			RefreshInterval:  NormalizeRefreshInterval(sf.RefreshInterval),
			LastSaveDir:      sf.LastSaveDir,
			SidebarWidth:     NormalizeSidebarWidth(sf.SidebarWidth),
			SplitOffset:      NormalizeSplitOffset(sf.SplitOffset),
			ResultColWidth:   sf.ResultColWidth,
			WindowMaximized:  sf.WindowMaximized,
			WindowFullscreen: sf.WindowFullscreen,
			WindowWidth:      NormalizeWindowWidth(sf.WindowWidth),
			WindowHeight:     NormalizeWindowHeight(sf.WindowHeight),
		}
	}
	s.loaded = true
	return nil
}

// Load 返回当前设置。文件不存在或非法时返回默认设置。
func (s *SettingsManager) Load() (SettingsFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return SettingsFile{QueryRowLimit: DefaultRowLimit}, err
	}
	return s.data, nil
}

// RowLimit 返回当前生效的查询行数上限，供查询路径直接读取。
// 读盘失败时退回默认值，保证查询不会因为设置文件损坏而失败。
func (s *SettingsManager) RowLimit() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return DefaultRowLimit
	}
	return s.data.QueryRowLimit
}

// Save 校验并覆盖保存设置，随后全量写回磁盘。
func (s *SettingsManager) Save(settings SettingsFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = SettingsFile{
		QueryRowLimit:    NormalizeRowLimit(settings.QueryRowLimit),
		Language:         settings.Language,
		RefreshInterval:  NormalizeRefreshInterval(settings.RefreshInterval),
		LastSaveDir:      settings.LastSaveDir,
		SidebarWidth:     NormalizeSidebarWidth(settings.SidebarWidth),
		SplitOffset:      NormalizeSplitOffset(settings.SplitOffset),
		ResultColWidth:   settings.ResultColWidth,
		WindowMaximized:  settings.WindowMaximized,
		WindowFullscreen: settings.WindowFullscreen,
		WindowWidth:      NormalizeWindowWidth(settings.WindowWidth),
		WindowHeight:     NormalizeWindowHeight(settings.WindowHeight),
	}
	s.loaded = true
	return s.flush()
}

// flush 把内存中的设置写回磁盘。
func (s *SettingsManager) flush() error {
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

// NormalizeRowLimit 把任意输入的行数上限收敛到合法区间：
// 负数与小于 RowLimitMin 的正数视为默认值，超过 RowLimitMax 的截断到上限。
// 显式传入 0 表示不限制，原样保留。
// NormalizeRefreshInterval 把定时刷新间隔收敛到 0（关闭）或 1–86400 秒。
func NormalizeRefreshInterval(v int) int {
	if v < 0 {
		return 0
	}
	if v > 86400 {
		return 86400
	}
	return v
}

func NormalizeRowLimit(v int) int {
	if v == RowLimitUnlimited {
		return RowLimitUnlimited
	}
	if v < RowLimitMin {
		return DefaultRowLimit
	}
	if v > RowLimitMax {
		return RowLimitMax
	}
	return v
}

// 布局记忆的合法区间。0 一律视为「未设置/自适应」。
const (
	SidebarWidthMin = 140
	SidebarWidthMax = 800
	SplitOffsetMin  = 0.15
	SplitOffsetMax  = 0.85
)

// NormalizeSidebarWidth 收敛侧边栏宽度：0 表示自适应；越界截断到合法区间。
func NormalizeSidebarWidth(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v < SidebarWidthMin {
		return SidebarWidthMin
	}
	if v > SidebarWidthMax {
		return SidebarWidthMax
	}
	return v
}

// NormalizeSplitOffset 收敛上下分割比：0 表示自适应；越界截断到 0.15~0.85。
func NormalizeSplitOffset(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v < SplitOffsetMin {
		return SplitOffsetMin
	}
	if v > SplitOffsetMax {
		return SplitOffsetMax
	}
	return v
}

// 窗口尺寸的合法区间。0 一律视为「未设置/自适应」。
const (
	WindowWidthMin  = 640
	WindowWidthMax  = 10000
	WindowHeightMin = 480
	WindowHeightMax = 10000
)

// NormalizeWindowWidth 收敛记忆的窗口宽度：0 表示自适应；越界截断到合法区间。
func NormalizeWindowWidth(v float64) float64 {
	return normalizeWindowDimension(v, WindowWidthMin, WindowWidthMax)
}

// NormalizeWindowHeight 收敛记忆的窗口高度：0 表示自适应；越界截断到合法区间。
func NormalizeWindowHeight(v float64) float64 {
	return normalizeWindowDimension(v, WindowHeightMin, WindowHeightMax)
}

func normalizeWindowDimension(v, min, max float64) float64 {
	if v <= 0 {
		return 0
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
