package fyneapp

import (
	"fmt"
	"image/color"
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

type runShortcut struct {
	name string
}

func (s *runShortcut) ShortcutName() string  { return s.name }
func (s *runShortcut) Key() fyne.KeyName     { return fyne.KeyReturn }
func (s *runShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

type stopShortcut struct {
	name string
}

func (s *stopShortcut) ShortcutName() string  { return s.name }
func (s *stopShortcut) Key() fyne.KeyName     { return fyne.KeyEscape }
func (s *stopShortcut) Mod() fyne.KeyModifier { return 0 }

type completionShortcut struct {
	name string
}

func (s *completionShortcut) ShortcutName() string  { return s.name }
func (s *completionShortcut) Key() fyne.KeyName     { return fyne.KeySpace }
func (s *completionShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

// Ctrl+D：在当前光标处添加一个光标（多个光标输入时同步编辑）。
type multiCursorShortcut struct{}

func (s *multiCursorShortcut) ShortcutName() string  { return "meteor.multiCursor" }
func (s *multiCursorShortcut) Key() fyne.KeyName     { return fyne.KeyName("d") }
func (s *multiCursorShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

type saveShortcut struct{}

func (s *saveShortcut) ShortcutName() string  { return "meteor.saveSQL" }
func (s *saveShortcut) Key() fyne.KeyName     { return fyne.KeyS }
func (s *saveShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

type renameShortcut struct{}

func (s *renameShortcut) ShortcutName() string  { return "meteor.renameTab" }
func (s *renameShortcut) Key() fyne.KeyName     { return fyne.KeyF2 }
func (s *renameShortcut) Mod() fyne.KeyModifier { return 0 }

type tabItemData struct {
	tab *QueryTab
}

type dbCacheEntry struct {
	databases []string
	tables    map[string][]clickhouse.TableInfo
	views     map[string][]clickhouse.TableInfo
	clusters  []clickhouse.ClusterInfo
	loaded    bool
	loading   bool
}

const (
	connStateUnknown int32 = iota
	connStateConnecting
	connStateConnected
	connStateFailed
)

var (
	connColorUnknown    = color.NRGBA{R: 0x9E, G: 0x9E, B: 0x9E, A: 0xFF}
	connColorConnecting = color.NRGBA{R: 0xF2, G: 0xB1, B: 0x05, A: 0xFF}
	connColorConnected  = color.NRGBA{R: 0x2E, G: 0xA0, B: 0x43, A: 0xFF}
	connColorFailed     = color.NRGBA{R: 0xD9, G: 0x30, B: 0x25, A: 0xFF}
)

type MainWindow struct {
	window fyne.Window

	sidebar          *widget.Tree
	sidebarScroll    *sidebarScroll
	lastSelectedNode widget.TreeNodeID
	editor           *sqlEditor
	status           *widget.Label
	resultTable      *ResultTable
	pageSize         int
	pageOffset       int

	autoRefresh          *time.Ticker
	refreshStop          chan struct{}
	refreshIntervalSec   int
	refreshDeadline      time.Time
	refreshCountdown     *widget.Label
	refreshCountdownStop chan struct{}

	tabBar    *CustomTabBar
	tabItems  []*tabItemData
	tabs      []*QueryTab
	activeIdx int

	connections  []config.Connection
	folders      []config.Folder
	activeConnID string
	connSelect   *widget.Select

	// 连接标识色（DBeaver 风格）：当前激活连接的最终色（连接自身 > 所属分组）
	// 联动连接树整行、标签栏、连接下拉框、结果标题条与底部状态栏连接块。
	connColorBand   *colorBand
	connSelectCard  *canvas.Rectangle
	editorTopBand   *colorBand
	resultHeaderBG  *canvas.Rectangle
	statusConnChip  *canvas.Rectangle
	statusConnLabel *widget.Label

	editorHidden    bool
	editorSplitOff  float64
	editorToggleBtn *widget.Button

	dbCache     map[string]*dbCacheEntry
	nodeWidgets []*treeNodeWidget

	connStates   map[string]int32
	connStatesMu sync.Mutex

	// connErrShown 记录「当前这一轮」已提醒过的连接错误（connID + 错误原文），
	// 实现同一轮失败只弹一次；重连/断开/成功后会清空，下次失败重新提醒。
	connErrShown map[string]bool

	mainSplit *container.Split
	root      fyne.CanvasObject

	sidebarLayout   *fixedWidthLayout
	sidebarBox      *fyne.Container
	sidebarSplitter *sidebarSplitter

	layoutStop chan struct{}

	// 窗口状态记忆：全屏开关与普通窗口尺寸，退出时写回 settings.json。
	windowState     *WindowStateTracker
	windowStateStop chan struct{}

	// 布局记忆：用户拖动后覆盖自适应默认值；退出时写回 settings.json。
	userSidebarWidth float64 // 0 表示未手动调整，走自适应
	userSplitOffset  float64 // 0 表示未手动调整，走自适应
	lastAutoSplit    float64 // 上次自适应计算出的分割比，用于识别用户手动拖动

	connDialog     *ConnectionDialog
	sidePanels     *SidePanels
	exporter       *ResultExporter
	searchScope    *widget.Select
	searchScopeBox *fyne.Container
	lastError      string
	lang           string // zh / en
	tr             langStrings

	pendingEdits []pendingEdit // 单元格编辑待提交队列
	pendingBar   *fyne.Container
	pendingLabel *widget.Label

	toastPopup  *widget.PopUp // 操作成功短暂提示（1.5 秒）
	emptyState  *fyne.Container
	emptyLabel  *widget.Label
	emptyAction *widget.Button

	// 内联 SQL 错误面板：结果区直接显示提炼后的错误，可展开原文（替代弹窗降级）。
	errorPanel     *fyne.Container
	errorSummary   *widget.Label
	errorDetails   *widget.Label
	errorToggleBtn *widget.Button
	errorExpanded  bool
	errorVisible   bool

	previewTimer *time.Timer // 单击表预览的延迟定时器（双击时取消）
	tableHints   tableHintCache
	manualKeyCol string // 手动指定的编辑定位列，空表示自动（与 onCellEdit 的 keySelect 同步）

	localizedBtns   []localizedButton
	localizedLabels []localizedLabel
	localizers      []func() // 所有语言敏感控件的统一刷新闭包
}

type localizedButton struct {
	button *widget.Button
	text   func(langStrings) string
}

type localizedLabel struct {
	label *widget.Label
	text  func(langStrings) string
}

// addLocalizer 注册一个语言切换时需要重新取文案的闭包。
// 闭包内部通过 mw.tr / tr() 读取，切换后自然取到新语言的文案。
func (mw *MainWindow) addLocalizer(fn func()) {
	mw.localizers = append(mw.localizers, fn)
}

func (mw *MainWindow) localizeButton(b *widget.Button, text func(langStrings) string) {
	mw.addLocalizer(func() { b.SetText(text(mw.tr)) })
}

func (mw *MainWindow) localizeLabel(l *widget.Label, text func(langStrings) string) {
	mw.addLocalizer(func() { l.SetText(text(mw.tr)) })
}

// refreshLocalized 即时更新所有已注册控件的文案（含侧边栏、下拉选项、状态栏）。
func (mw *MainWindow) refreshLocalized() {
	for _, fn := range mw.localizers {
		fn()
	}
	if mw.pendingLabel != nil {
		mw.pendingLabel.SetText(fmt.Sprintf(mw.tr.PendingFmt, len(mw.pendingEdits)))
	}
	if mw.sidePanels != nil {
		mw.sidePanels.refreshLanguage()
	}
}

// pendingEdit 表示一条尚未应用到数据库的单元格修改。
type pendingEdit struct {
	row      int
	col      int
	oldValue string
	newValue string
	table    string
	column   string
	sql      string
}

func NewMainWindow(w fyne.Window) *MainWindow {
	mw := &MainWindow{
		window:       w,
		dbCache:      make(map[string]*dbCacheEntry),
		connStates:   make(map[string]int32),
		connErrShown: make(map[string]bool),
	}
	// 偏好：语言与定时刷新间隔都从 settings.json 恢复
	var savedColWidths map[string]float64
	if settings, err := Backend().GetSettings(); err == nil {
		if settings.Language != "" {
			mw.lang = normalizeLanguage(settings.Language)
		} else {
			mw.lang = detectLanguage()
		}
		mw.refreshIntervalSec = settings.RefreshInterval
		mw.userSidebarWidth = settings.SidebarWidth
		mw.userSplitOffset = settings.SplitOffset
		savedColWidths = settings.ResultColWidth
	} else {
		mw.lang = detectLanguage()
	}
	if mw.lang == "" {
		mw.lang = "zh"
	}
	mw.tr = stringsFor(mw.lang)
	SetCurrentLang(mw.lang)
	mw.connDialog = NewConnectionDialog(w, mw.refreshSidebar)
	mw.loadTabs()
	mw.buildUI()
	if mw.resultTable != nil {
		mw.resultTable.SetSavedColumnWidths(savedColWidths)
	}
	mw.refreshSidebar()
	mw.restoreActiveTab()
	mw.registerShortcuts()
	mw.setupLifecycle()
	mw.setupMenu()
	mw.root = mw.layout()
	if mw.refreshIntervalSec > 0 {
		mw.onToggleAutoRefresh(mw.refreshIntervalSec)
	}
	return mw
}

func (mw *MainWindow) CanvasObject() fyne.CanvasObject { return mw.root }

// knownTables 返回带库名限定的表/视图候选（db.table），按连接缓存 2 分钟。
func (mw *MainWindow) knownTables() []string {
	if mw.activeConnID == "" {
		return nil
	}
	return mw.cachedTableHints()
}

func (mw *MainWindow) knownColumns() []string {
	res := mw.resultTable.Result()
	if res == nil {
		return nil
	}
	names := make([]string, 0, len(res.Columns))
	for _, c := range res.Columns {
		names = append(names, c.Name)
	}
	return names
}

func (mw *MainWindow) registerShortcuts() {
	canvas := mw.window.Canvas()
	canvas.AddShortcut(&runShortcut{name: "meteor.run"}, func(_ fyne.Shortcut) {
		mw.onRunQuery()
	})
	canvas.AddShortcut(&stopShortcut{name: "meteor.stop"}, func(_ fyne.Shortcut) {
		// Esc 优先退出多光标模式，否则停止查询
		if mw.editor.MultiCursorCount() > 0 && mw.editor.focused {
			mw.editor.ClearCursors()
			mw.status.SetText(tr("已取消多光标"))
			return
		}
		mw.onStopQuery()
	})
	canvas.AddShortcut(&completionShortcut{name: "meteor.complete"}, func(_ fyne.Shortcut) {
		mw.editor.TriggerCompletion()
	})
	canvas.AddShortcut(&multiCursorShortcut{}, func(_ fyne.Shortcut) {
		mw.editor.AddCursorHere()
		mw.status.SetText(fmt.Sprintf(tr("多光标：%d 个（输入时同步，Esc 取消）"), mw.editor.MultiCursorCount()))
	})
	canvas.AddShortcut(&saveShortcut{}, func(_ fyne.Shortcut) {
		mw.onSaveSQLFile()
	})
	canvas.AddShortcut(&renameShortcut{}, func(_ fyne.Shortcut) {
		mw.onRenameTab()
	})
}

func (mw *MainWindow) setupLifecycle() {
	mw.window.SetCloseIntercept(func() {
		mw.saveTabs()
		mw.saveLayout()
		mw.saveWindowState()
		if mw.layoutStop != nil {
			close(mw.layoutStop)
			mw.layoutStop = nil
		}
		if mw.windowStateStop != nil {
			close(mw.windowStateStop)
			mw.windowStateStop = nil
		}
		if mw.refreshStop != nil {
			close(mw.refreshStop)
			mw.refreshStop = nil
		}
		mw.stopRefreshCountdown()
		mw.window.Close()
	})
	mw.startLayoutWatcher()
}

func (mw *MainWindow) startLayoutWatcher() {
	stop := make(chan struct{})
	mw.layoutStop = stop
	var last fyne.Size
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				size := mw.window.Canvas().Size()
				if size == last {
					continue
				}
				last = size
				fyne.Do(func() { mw.ApplyAdaptiveLayout() })
			}
		}
	}()
}

// switchLanguage 切换到指定语言并持久化，立即重建菜单与全部界面文案。
// code 为空时按当前语言取反（兼容旧调用）。
func (mw *MainWindow) switchLanguage(code string) {
	if code == "" {
		code = "en"
		if mw.lang == "en" {
			code = "zh"
		}
	}
	code = normalizeLanguage(code)
	if code == mw.lang {
		return
	}
	settings, err := Backend().GetSettings()
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	settings.Language = code
	if _, err := Backend().SaveSettings(settings); err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.applyLanguage(code)
}

// applyLanguage 应用语言到全局状态并刷新所有界面控件。
func (mw *MainWindow) applyLanguage(code string) {
	code = normalizeLanguage(code)
	mw.lang = code
	mw.tr = stringsFor(code)
	SetCurrentLang(code)
	mw.setupMenu()        // 按新语言重建菜单
	mw.refreshLocalized() // 刷新工具栏、侧边栏、下拉、状态栏等全部已注册控件
}

// buildLanguageMenuItem 生成「语言」子菜单，列出所有已注册语言。
// 新增语言包后会自动出现在菜单里，无需改动 UI 代码。
func (mw *MainWindow) buildLanguageMenuItem() *fyne.MenuItem {
	langs := SupportedLanguages()
	items := make([]*fyne.MenuItem, 0, len(langs))
	for _, code := range langs {
		c := code // 闭包捕获
		label := LanguageName(code)
		if code == mw.lang {
			label = "✓ " + label
		}
		items = append(items, fyne.NewMenuItem(label, func() { mw.switchLanguage(c) }))
	}
	item := fyne.NewMenuItem(mw.tr.Language, nil)
	item.ChildMenu = fyne.NewMenu(mw.tr.Language, items...)
	return item
}

// buildMenu 按当前语言构建主菜单，供启动与语言切换时重建。
func (mw *MainWindow) buildMenu() *fyne.MainMenu {
	return fyne.NewMainMenu(
		fyne.NewMenu(mw.tr.File,
			fyne.NewMenuItem(mw.tr.NewConnection, mw.onNewConnection),
			fyne.NewMenuItem(mw.tr.NewTab, mw.onNewTab),
			fyne.NewMenuItem(mw.tr.OpenSQL, mw.onOpenSQLFile),
			fyne.NewMenuItem(mw.tr.SaveSQL, mw.onSaveSQLFile),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.Exit, mw.window.Close),
		),
		fyne.NewMenu(mw.tr.Edit,
			fyne.NewMenuItem(mw.tr.ToggleComment, mw.onToggleComment),
			fyne.NewMenuItem(mw.tr.FormatSQL, mw.onFormatSQL),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.ClearEditor, mw.onClearEditor),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.QuerySettings, mw.showQuerySettings),
		),
		fyne.NewMenu(mw.tr.Navigate,
			fyne.NewMenuItem(mw.tr.RefreshSidebar, mw.refreshSidebar),
		),
		fyne.NewMenu(mw.tr.Database,
			fyne.NewMenuItem(mw.tr.TestConn, mw.onTestActiveConn),
			fyne.NewMenuItem(mw.tr.Explain, mw.onExplain),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.LastError, func() {
				if mw.lastError == "" {
					dialog.ShowInformation(mw.tr.Tip, mw.tr.NoError, mw.window)
					return
				}
				d := dialog.NewInformation(mw.tr.ErrorDetail, mw.lastError, mw.window)
				d.Resize(fyne.NewSize(640, 400))
				d.Show()
			}),
		),
		fyne.NewMenu(mw.tr.Window,
			fyne.NewMenuItem(mw.tr.NewTab, mw.onNewTab),
			fyne.NewMenuItem(mw.tr.RenameTab+" (F2)", mw.onRenameTab),
			fyne.NewMenuItem(mw.tr.CloseTab, mw.onCloseTab),
			fyne.NewMenuItemSeparator(),
			mw.buildLanguageMenuItem(),
		),
		fyne.NewMenu(mw.tr.Help,
			fyne.NewMenuItem(mw.tr.About, func() {
				d := dialog.NewInformation(mw.tr.AboutTitle, mw.tr.AboutMsg, mw.window)
				d.Show()
			}),
		),
	)
}

func (mw *MainWindow) setupMenu() {
	mw.window.SetMainMenu(mw.buildMenu())
}

func (mw *MainWindow) layout() fyne.CanvasObject {
	// 需要随语言即时更新的控件统一注册
	locBtn := func(text func(langStrings) string, onTap func()) *widget.Button {
		b := widget.NewButton(text(mw.tr), onTap)
		mw.localizeButton(b, text)
		return b
	}
	locLabel := func(text func(langStrings) string) *widget.Label {
		l := widget.NewLabel(text(mw.tr))
		mw.localizeLabel(l, text)
		return l
	}

	runBtn := widget.NewButton(mw.tr.Run, mw.onRunQuery)
	runBtn.Importance = widget.HighImportance
	mw.localizeButton(runBtn, func(t langStrings) string { return t.Run })
	stopBtn := widget.NewButton(mw.tr.Stop, mw.onStopQuery)
	mw.localizeButton(stopBtn, func(t langStrings) string { return t.Stop })

	connNames := mw.connSelectNames()
	connSelect := widget.NewSelect(connNames, func(s string) {
		mw.onSelectConnByName(s)
	})
	connSelect.PlaceHolder = mw.tr.SelectConnHint
	mw.addLocalizer(func() {
		connSelect.PlaceHolder = mw.tr.SelectConnHint
		connSelect.Refresh()
	})
	mw.connSelect = connSelect
	mw.syncConnSelect()

	card, connSelectBox := colorCard(container.NewThemeOverride(connSelect,
		transparentSelectTheme{Theme: fyne.CurrentApp().Settings().Theme()}))
	card.SetMinSize(fyne.NewSize(136, 0))
	mw.connSelectCard = card
	connSelectBox.Resize(fyne.NewSize(144, connSelect.MinSize().Height))

	mw.editorToggleBtn = widget.NewButton(mw.tr.HideEditor, mw.onToggleEditor)
	mw.addLocalizer(func() {
		if mw.editorHidden {
			mw.editorToggleBtn.SetText(mw.tr.ShowEditor)
		} else {
			mw.editorToggleBtn.SetText(mw.tr.HideEditor)
		}
	})
	editorToggle := mw.editorToggleBtn

	// 单行工具栏（DBeaver 风格）：左侧执行/编辑器操作可横向滚动，
	// 右侧连接选择器与新建连接按钮固定可见，窄窗口下不会被挤出屏幕。
	toolbarActions := container.NewHBox(
		runBtn, stopBtn,
		widget.NewSeparator(),
		locBtn(func(t langStrings) string { return t.Comment }, mw.onToggleComment),
		locBtn(func(t langStrings) string { return t.Clear }, mw.onClearEditor),
		locBtn(func(t langStrings) string { return t.Format }, mw.onFormatSQL),
		locBtn(func(t langStrings) string { return t.OpenSQL }, mw.onOpenSQLFile),
		locBtn(func(t langStrings) string { return t.SaveSQL }, mw.onSaveSQLFile),
		editorToggle,
	)
	connArea := container.NewHBox(
		locLabel(func(t langStrings) string { return t.ConnLabel }), connSelectBox,
		locBtn(func(t langStrings) string { return t.NewConnShort }, mw.onNewConnection),
	)
	toolbar := container.NewPadded(container.NewBorder(
		nil, nil, nil, connArea, container.NewHScroll(toolbarActions),
	))

	// 编辑器左侧色条与结果区标题色条联动；必须在 editorBox 构造前创建，
	// 否则该色条只会被更新、永远不会进入布局。
	mw.editorTopBand = newColorBand()
	editorBox := container.NewBorder(
		nil, nil, mw.editorTopBand.Object(), nil,
		mw.editor.EditorObject(),
	)

	mw.refreshCountdown = widget.NewLabel("")
	mw.refreshCountdown.Hide()
	mw.addLocalizer(func() { mw.updateRefreshCountdownLabel() })

	mw.exporter = NewResultExporter(mw.window)
	exportBtn := widget.NewButton(mw.tr.Export, func() {
		if mw.resultTable.Result() != nil {
			mw.exporter.ExportVisible(mw.resultTable)
		}
	})
	mw.localizeButton(exportBtn, func(t langStrings) string { return t.Export })

	pageSizeSelect := widget.NewSelect([]string{"50", "100", "200", "500"}, func(s string) {
		fmt.Sscanf(s, "%d", &mw.pageSize)
		mw.pageOffset = 0
	})
	pageSizeSelect.Selected = "100"

	prevBtn := locBtn(func(t langStrings) string { return t.Prev }, func() {
		if mw.pageOffset >= mw.pageSize {
			mw.pageOffset -= mw.pageSize
			mw.onRunQuery()
		}
	})
	nextBtn := locBtn(func(t langStrings) string { return t.Next }, func() {
		mw.pageOffset += mw.pageSize
		mw.onRunQuery()
	})

	paging := container.NewHBox(
		locLabel(func(t langStrings) string { return t.PageSize }), pageSizeSelect,
		prevBtn, nextBtn,
	)

	var explainBtn *widget.Button
	explainBtn = widget.NewButton("EXPLAIN ▾", func() {
		menu := fyne.NewMenu("EXPLAIN",
			fyne.NewMenuItem("EXPLAIN", func() { mw.onExplainWithMode("EXPLAIN") }),
			fyne.NewMenuItem("EXPLAIN AST", func() { mw.onExplainWithMode("EXPLAIN AST") }),
			fyne.NewMenuItem("EXPLAIN PLAN", func() { mw.onExplainWithMode("EXPLAIN PLAN") }),
			fyne.NewMenuItem("EXPLAIN PIPELINE", func() { mw.onExplainWithMode("EXPLAIN PIPELINE") }),
		)
		widget.ShowPopUpMenuAtPosition(menu, mw.window.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(explainBtn))
	})

	// 手动刷新：重跑当前 SQL 并保留旧结果，避免画面闪空。
	manualRefreshBtn := widget.NewButton(mw.tr.Refresh, func() {
		if mw.editor.Text != "" {
			mw.runSQL(mw.editor.Text, true)
		}
	})
	mw.localizeButton(manualRefreshBtn, func(t langStrings) string { return t.Refresh })

	refreshMenu := fyne.NewMenu(tr("定时刷新"),
		fyne.NewMenuItem(tr("每 5 秒"), func() { mw.onToggleAutoRefresh(5) }),
		fyne.NewMenuItem(tr("每 10 秒"), func() { mw.onToggleAutoRefresh(10) }),
		fyne.NewMenuItem(tr("每 30 秒"), func() { mw.onToggleAutoRefresh(30) }),
		fyne.NewMenuItem(tr("每 60 秒"), func() { mw.onToggleAutoRefresh(60) }),
		fyne.NewMenuItem(tr("每 300 秒"), func() { mw.onToggleAutoRefresh(300) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("自定义间隔..."), func() { mw.showCustomRefreshDialog() }),
		fyne.NewMenuItem(tr("停止"), func() { mw.onToggleAutoRefresh(0) }),
	)
	refreshBtn := widget.NewButtonWithIcon(mw.tr.AutoRefresh, nil, func() {})
	refreshBtn.OnTapped = func() {
		widget.ShowPopUpMenuAtPosition(refreshMenu, mw.window.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(refreshBtn))
	}
	mw.localizeButton(refreshBtn, func(t langStrings) string { return t.AutoRefresh })

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder(mw.tr.SearchPlaceholder)
	mw.addLocalizer(func() {
		searchEntry.SetPlaceHolder(mw.tr.SearchPlaceholder)
		searchEntry.Refresh()
	})
	searchEntry.OnChanged = func(text string) {
		mw.resultTable.SetSearch(text)
		mw.updateStatus()
		mw.updateEmptyState()
	}
	searchEntry.Validator = nil

	// 单列搜索范围：首次为「全列」，结果就绪后动态填充列名。
	mw.searchScope = widget.NewSelect([]string{tr("全列")}, func(label string) {
		col := -1
		if res := mw.resultTable.Result(); res != nil && label != tr("全列") {
			for i, c := range res.Columns {
				if c.Name == label {
					col = i
					break
				}
			}
		}
		mw.resultTable.SetSearchColumn(col)
		mw.updateStatus()
	})
	mw.searchScope.Selected = tr("全列")

	clearSearchBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), func() {
		searchEntry.SetText("")
		mw.resultTable.SetSearch("")
		mw.updateStatus()
	})
	clearSearchBtn.Importance = widget.LowImportance

	// 三个控件统一高度并零间距拼成一组，避免各自 MinSize 高度不同导致上下错位，
	// 也避免白色方框在着色标题条上散落得零碎难看。
	searchControls, ctrlH := resultSearchControls(searchEntry, mw.searchScope, clearSearchBtn)
	mw.searchScopeBox = searchControls.Objects[1].(*fyne.Container)
	// 语言切换后重建「全列」选项（若已有结果则保留列名列表）
	mw.addLocalizer(func() {
		if mw.searchScope == nil {
			return
		}
		allLabel := tr("全列")
		options := []string{allLabel}
		if res := mw.resultTable.Result(); res != nil {
			for _, c := range res.Columns {
				options = append(options, c.Name)
			}
		}
		mw.searchScope.Options = options
		mw.searchScope.Selected = allLabel
		mw.searchScope.Refresh()
		mw.resultTable.SetSearchColumn(-1)
	})

	multiFilterBtn := widget.NewButton(mw.tr.MultiFilter, mw.showMultiFilterDialog)
	mw.localizeButton(multiFilterBtn, func(t langStrings) string { return t.MultiFilter })
	restoreColsBtn := widget.NewButton(mw.tr.RestoreColumns, func() {
		mw.resultTable.RestoreAllColumns()
		mw.status.SetText(tr("已恢复全部隐藏列"))
	})
	mw.localizeButton(restoreColsBtn, func(t langStrings) string { return t.RestoreColumns })

	resultHeaderInner := container.NewVBox(
		container.NewHBox(
			locLabel(func(t langStrings) string { return t.Results }),
			layout.NewSpacer(),
			locLabel(func(t langStrings) string { return t.Search }), searchControls,
			layout.NewSpacer(),
			// 状态文字单独限宽：过长内容在自身内部省略，不能把右侧按钮挤出窗口。
			container.NewGridWrap(fyne.NewSize(240, ctrlH), mw.status),
		),
		container.NewHBox(
			paging,
			layout.NewSpacer(),
			mw.refreshCountdown,
			multiFilterBtn,
			restoreColsBtn,
			manualRefreshBtn,
			explainBtn,
			refreshBtn,
			exportBtn,
		),
	)
	// 结果区标题条：叠一层随连接着色的淡色底 + 左侧实色竖条，DBeaver 风格的环境标识。
	mw.resultHeaderBG = canvas.NewRectangle(nil)
	mw.connColorBand = newColorBand()
	resultHeader := container.NewStack(
		mw.resultHeaderBG,
		container.NewBorder(nil, nil, mw.connColorBand.Object(), nil, resultHeaderInner),
	)
	// 待提交条：单元格编辑后并不立即执行，先进入队列，统一应用/撤销。
	mw.pendingLabel = widget.NewLabel(fmt.Sprintf(mw.tr.PendingFmt, 0))
	mw.pendingBar = container.NewHBox(
		mw.pendingLabel,
		locBtn(func(t langStrings) string { return t.Apply }, mw.applyPendingEdits),
		locBtn(func(t langStrings) string { return t.Discard }, mw.discardPendingEdits),
		locBtn(func(t langStrings) string { return t.FillEditor }, mw.fillPendingEditsToEditor),
	)
	mw.pendingBar.Hide()

	// 空结果空态：覆盖在表格之上，按结果状态切换显示。
	mw.emptyLabel = widget.NewLabelWithStyle(tr("查询完成，0 行"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	mw.emptyAction = widget.NewButton(tr("清除筛选"), func() {
		searchEntry.SetText("")
		mw.resultTable.SetSearch("")
		mw.onRunQuery()
	})
	mw.emptyAction.Hide()
	mw.emptyState = container.NewVBox(
		widget.NewLabelWithStyle("∅", fyne.TextAlignCenter, fyne.TextStyle{Monospace: true, Bold: true}),
		mw.emptyLabel,
		mw.emptyAction,
	)
	mw.emptyState.Hide()
	mw.addLocalizer(func() {
		mw.emptyLabel.SetText(tr("查询完成，0 行"))
		mw.emptyAction.SetText(tr("清除筛选"))
		mw.updateEmptyState()
	})

	// 内联 SQL 错误面板：提炼 Code + 一句话原因，点「展开原文」看完整错误。
	mw.errorSummary = widget.NewLabel("")
	mw.errorSummary.Wrapping = fyne.TextWrapWord
	mw.errorDetails = widget.NewLabel("")
	mw.errorDetails.Wrapping = fyne.TextWrapWord
	mw.errorToggleBtn = widget.NewButton(tr("展开原文"), func() {
		mw.errorExpanded = !mw.errorExpanded
		if mw.errorExpanded {
			mw.errorDetails.Show()
			mw.errorToggleBtn.SetText(tr("收起原文"))
		} else {
			mw.errorDetails.Hide()
			mw.errorToggleBtn.SetText(tr("展开原文"))
		}
		mw.errorPanel.Refresh()
	})
	mw.errorDetails.Hide()
	mw.errorPanel = container.NewVBox(
		widget.NewLabelWithStyle(tr("SQL 执行出错"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		mw.errorSummary,
		mw.errorToggleBtn,
		mw.errorDetails,
	)
	mw.errorPanel.Hide()
	mw.addLocalizer(func() {
		if mw.errorExpanded {
			mw.errorToggleBtn.SetText(tr("收起原文"))
		} else {
			mw.errorToggleBtn.SetText(tr("展开原文"))
		}
	})
	resultStack := container.NewStack(mw.resultTable.Widget(), mw.emptyState, mw.errorPanel)

	resultBox := container.NewBorder(
		resultHeader, mw.pendingBar, nil, nil,
		resultStack,
	)

	mainSplit := container.NewVSplit(editorBox, resultBox)
	mainSplit.Offset = 0.48

	topInner := container.NewBorder(mw.tabBar, nil, nil, nil, mainSplit)
	center := container.NewBorder(toolbar, nil, nil, nil, topInner)

	mw.sidePanels = NewSidePanels(mw.window, mw.editor, mw)
	mw.sidebarLayout = &fixedWidthLayout{width: 220}
	mw.sidebarBox = container.New(mw.sidebarLayout, mw.sidePanels.Content())
	mw.sidebarSplitter = newSidebarSplitter(mw)
	sideArea := container.NewHBox(mw.sidebarBox, mw.sidebarSplitter)
	split := container.NewBorder(nil, nil, sideArea, nil, center)

	// 底部状态栏连接色块（DBeaver 风格）：左下角显示当前连接名与标识色，
	// 只给色块本身铺淡色底，右侧留白保持状态栏清爽。
	mw.statusConnChip = canvas.NewRectangle(nil)
	mw.statusConnChip.CornerRadius = 2
	mw.statusConnLabel = widget.NewLabel("")
	mw.statusConnLabel.Truncation = fyne.TextTruncateEllipsis
	mw.addLocalizer(func() {
		if mw.statusConnLabel == nil {
			return
		}
		name := mw.connNameByID(mw.activeConnID)
		if name == "" {
			name = tr("未选择连接")
		}
		mw.statusConnLabel.SetText(name)
	})
	statusConnBox := container.NewStack(
		mw.statusConnChip,
		container.NewPadded(mw.statusConnLabel),
	)
	root := container.NewBorder(nil, container.NewHBox(statusConnBox, layout.NewSpacer()), nil, nil, split)

	mw.mainSplit = mainSplit
	// refreshSidebar 在 layout 之前执行，那时着色控件尚未创建；
	// 所有控件就位后补应用一次，确保启动时恢复已配置的连接/分组颜色。
	mw.applyConnColor()
	return root
}

// resultSearchControls 把搜索输入、范围下拉与清空按钮统一高度、零间距拼成一组，
// 返回该组控件与统一高度，供结果标题条对齐其它元素使用。
func resultSearchControls(searchEntry *widget.Entry, scope *widget.Select, clearBtn *widget.Button) (*fyne.Container, float32) {
	ctrlH := fyne.Max(searchEntry.MinSize().Height, scope.MinSize().Height)
	ctrlH = fyne.Max(ctrlH, clearBtn.MinSize().Height)
	searchBox := container.NewGridWrap(fyne.NewSize(180, ctrlH), searchEntry)
	scopeBox := container.NewGridWrap(fyne.NewSize(96, ctrlH), scope)
	clearBox := container.NewGridWrap(fyne.NewSize(ctrlH, ctrlH), clearBtn)
	return container.New(layout.NewCustomPaddedHBoxLayout(0), searchBox, scopeBox, clearBox), ctrlH
}

type fixedWidthLayout struct {
	width float32
}

func (l *fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	min := fyne.NewSize(l.width, 0)
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		ms := o.MinSize()
		if ms.Height > min.Height {
			min.Height = ms.Height
		}
	}
	if min.Height < 300 {
		min.Height = 300
	}
	return min
}

func (l *fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		o.Resize(fyne.NewSize(l.width, size.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}

func (mw *MainWindow) ApplyAdaptiveLayout() {
	canvasSize := mw.window.Canvas().Size()
	if canvasSize.Width <= 0 || canvasSize.Height <= 0 {
		return
	}

	sidebarWidth := canvasSize.Width * 0.18
	if sidebarWidth < 180 {
		sidebarWidth = 180
	}
	if sidebarWidth > 360 {
		sidebarWidth = 360
	}
	if mw.userSidebarWidth > 0 {
		sidebarWidth = float32(mw.userSidebarWidth)
	}
	if mw.sidebarLayout != nil && mw.sidebarLayout.width != sidebarWidth {
		mw.sidebarLayout.width = sidebarWidth
		if mw.sidebarBox != nil {
			mw.sidebarBox.Refresh()
		}
	}

	if mw.mainSplit != nil {
		var splitOffset float64
		switch {
		case canvasSize.Height < 560:
			splitOffset = 0.38
		case canvasSize.Height < 720:
			splitOffset = 0.42
		case canvasSize.Height < 900:
			splitOffset = 0.48
		default:
			splitOffset = 0.52
		}
		// 若当前实际分割比与上次自适应值不同，说明用户手动拖动了分割条，记录下来不再覆盖。
		if mw.lastAutoSplit > 0 && math.Abs(mw.mainSplit.Offset-mw.lastAutoSplit) > 0.001 {
			mw.userSplitOffset = mw.mainSplit.Offset
		}
		if mw.userSplitOffset > 0 {
			splitOffset = mw.userSplitOffset
		}
		if mw.mainSplit.Offset != splitOffset {
			mw.mainSplit.Offset = splitOffset
			mw.mainSplit.Refresh()
		}
		mw.lastAutoSplit = mw.mainSplit.Offset
	}
}

// saveLayout 把当前布局（侧边栏宽度、分割比、结果表列宽）写回 settings.json。
func (mw *MainWindow) saveLayout() {
	settings, err := Backend().GetSettings()
	if err != nil {
		return
	}
	if mw.sidebarLayout != nil {
		settings.SidebarWidth = float64(mw.sidebarLayout.width)
	}
	if mw.mainSplit != nil {
		settings.SplitOffset = mw.mainSplit.Offset
	}
	if mw.resultTable != nil {
		settings.ResultColWidth = mw.resultTable.ColumnWidths()
	}
	_, _ = Backend().SaveSettings(settings)
}
