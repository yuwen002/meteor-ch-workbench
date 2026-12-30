package fyneapp

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

type ConnectionDialog struct {
	window  fyne.Window
	onSaved func()
}

func NewConnectionDialog(w fyne.Window, onSaved func()) *ConnectionDialog {
	return &ConnectionDialog{window: w, onSaved: onSaved}
}

func (cd *ConnectionDialog) showNew() {
	cd.buildEditDialog("", nil)
}

func (cd *ConnectionDialog) showEdit(connID string) {
	var existing *config.Connection
	if connID != "" {
		if conn, err := Backend().GetConnection(connID); err == nil && conn != nil {
			existing = conn
		}
	}
	cd.buildEditDialog(connID, existing)
}

func (cd *ConnectionDialog) showDelete(connID string) {
	conn, err := Backend().GetConnection(connID)
	name := connID
	if err == nil && conn != nil {
		name = conn.Name
	}
	dialog.ShowConfirm(tr("删除连接"), fmt.Sprintf(tr("确定要删除连接 %q 吗？"), name), func(ok bool) {
		if !ok {
			return
		}
		if err := Backend().DeleteConnection(connID); err != nil {
			dialog.ShowError(err, cd.window)
			return
		}
		if cd.onSaved != nil {
			cd.onSaved()
		}
	}, cd.window)
}

func (cd *ConnectionDialog) showEditFolder(folderID string) {
	folders, _ := Backend().GetFolders()
	var existing *config.Folder
	for _, f := range folders {
		if f.ID == folderID {
			fcopy := f
			existing = &fcopy
			break
		}
	}
	if existing == nil {
		dialog.ShowError(fmt.Errorf(tr("分组不存在: %s"), folderID), cd.window)
		return
	}

	name := widget.NewEntry()
	name.SetText(existing.Name)

	colorSelect := newColorSelect(existing.Color)

	formItems := []*widget.FormItem{
		{Text: tr("分组名称"), Widget: name},
		{Text: tr("标识颜色"), Widget: colorSelect.Object()},
	}
	dlg := dialog.NewForm(tr("编辑分组"), tr("保存"), tr("取消"), formItems, func(ok bool) {
		if !ok {
			return
		}
		if name.Text == "" {
			dialog.ShowInformation(tr("提示"), tr("名称不能为空"), cd.window)
			return
		}
		existing.Name = name.Text
		existing.Color = colorSelect.Value()
		if err := Backend().SaveFolder(*existing); err != nil {
			dialog.ShowError(err, cd.window)
			return
		}
		if cd.onSaved != nil {
			cd.onSaved()
		}
	}, cd.window)
	dlg.Resize(fyne.NewSize(360, 180))
	dlg.Show()
}

// protocolOptions 是连接协议下拉的选项（显示文本 → 配置值）。
var protocolOptions = []string{"Native (TCP)", "HTTP"}

func protocolDisplay(protocol string) string {
	if strings.EqualFold(protocol, "native") {
		return protocolOptions[0]
	}
	return protocolOptions[1]
}

func protocolValue(display string) string {
	if strings.HasPrefix(strings.ToLower(display), "native") {
		return "native"
	}
	return "http"
}

// defaultPortForProtocol 与旧版 ConnectionModal 保持一致：切换协议时若当前端口是另一协议的默认端口，则跟着切换。
func defaultPortForProtocol(protocol string) int {
	if protocol == "native" {
		return 9000
	}
	return 8123
}

func (cd *ConnectionDialog) buildEditDialog(connID string, existing *config.Connection) {
	name := widget.NewEntry()
	host := widget.NewEntry()
	host.SetText("localhost")
	port := widget.NewEntry()
	port.SetText("9000")
	user := widget.NewEntry()
	user.SetText("default")
	password := widget.NewPasswordEntry()
	database := widget.NewEntry()

	// 协议 / 安全连接 / 压缩：这三项在旧的 Fyne 表单中缺失，编辑时会丢失配置。
	protocolSelect := widget.NewSelect(protocolOptions, func(display string) {
		// 仅当端口仍是「另一协议的默认端口」时自动跟随切换，避免覆盖用户自定义端口。
		newProtocol := protocolValue(display)
		currentPort, _ := strconv.Atoi(port.Text)
		otherDefault := defaultPortForProtocol("native")
		if newProtocol == "native" {
			otherDefault = defaultPortForProtocol("http")
		}
		if currentPort == otherDefault {
			port.SetText(strconv.Itoa(defaultPortForProtocol(newProtocol)))
		}
	})
	protocolSelect.Selected = protocolOptions[1] // 默认 HTTP，与旧版一致
	secureCheck := widget.NewCheck(tr("安全连接 (TLS / HTTPS)"), nil)
	secureCheck.SetChecked(false)
	compressCheck := widget.NewCheck(tr("启用传输压缩 (LZ4)"), nil)
	compressCheck.SetChecked(true)

	var folderNames []string
	var folderIDs []string
	folderNames = append(folderNames, tr("(根级)"))
	folderIDs = append(folderIDs, "")
	folders, _ := Backend().GetFolders()
	for _, f := range folders {
		folderNames = append(folderNames, f.Name)
		folderIDs = append(folderIDs, f.ID)
	}
	folderSelect := widget.NewSelect(folderNames, func(_ string) {})
	folderSelect.Selected = folderNames[0]

	isNew := existing == nil
	colorSelect := newColorSelect("")
	if !isNew {
		colorSelect = newColorSelect(existing.Color)
	}

	title := tr("新建连接")
	if !isNew {
		title = tr("编辑连接")
		name.SetText(existing.Name)
		host.SetText(existing.Host)
		port.SetText(strconv.Itoa(existing.Port))
		user.SetText(existing.User)
		password.SetText(existing.Password)
		database.SetText(existing.Database)
		protocolSelect.Selected = protocolDisplay(existing.Protocol)
		secureCheck.SetChecked(existing.Secure)
		compressCheck.SetChecked(existing.UseCompress)
		if existing.FolderID != "" {
			for i, fid := range folderIDs {
				if fid == existing.FolderID {
					folderSelect.Selected = folderNames[i]
					break
				}
			}
		}
	}

	formItems := []*widget.FormItem{
		{Text: tr("连接名称"), Widget: name},
		{Text: tr("所属分组"), Widget: folderSelect},
		{Text: tr("标识颜色"), Widget: colorSelect.Object()},
		{Text: tr("协议"), Widget: protocolSelect},
		{Text: tr("主机"), Widget: host},
		{Text: tr("端口"), Widget: port},
		{Text: tr("用户名"), Widget: user},
		{Text: tr("密码"), Widget: password},
		{Text: tr("默认数据库"), Widget: database},
		{Text: tr("安全连接"), Widget: secureCheck},
		{Text: tr("传输压缩"), Widget: compressCheck},
	}

	var dlg dialog.Dialog
	saveBtn := widget.NewButton(tr("保存"), func() {
		p, _ := strconv.Atoi(port.Text)
		if p == 0 {
			p = 9000
		}
		folderIdx := 0
		for i, fn := range folderNames {
			if fn == folderSelect.Selected {
				folderIdx = i
				break
			}
		}
		folderID := folderIDs[folderIdx]

		conn := config.Connection{
			Name:        name.Text,
			FolderID:    folderID,
			Host:        host.Text,
			Port:        p,
			Protocol:    protocolValue(protocolSelect.Selected),
			User:        user.Text,
			Password:    password.Text,
			Database:    database.Text,
			Secure:      secureCheck.Checked,
			UseCompress: compressCheck.Checked,
			Color:       colorSelect.Value(),
		}
		if isNew {
			conn.GenID()
		} else {
			conn.ID = connID
		}
		conn.Normalize()

		if err := Backend().SaveConnection(conn); err != nil {
			dialog.ShowError(err, cd.window)
			return
		}
		if cd.onSaved != nil {
			cd.onSaved()
		}
		dlg.Hide()
	})
	saveBtn.Importance = widget.HighImportance

	testBtn := widget.NewButton(tr("测试连接"), func() {
		p, _ := strconv.Atoi(port.Text)
		if p == 0 {
			p = 9000
		}
		conn := config.Connection{
			Name:        name.Text,
			Host:        host.Text,
			Port:        p,
			Protocol:    protocolValue(protocolSelect.Selected),
			User:        user.Text,
			Password:    password.Text,
			Database:    database.Text,
			Secure:      secureCheck.Checked,
			UseCompress: compressCheck.Checked,
		}
		conn.Normalize()
		if err := Backend().TestConnection(conn); err != nil {
			dialog.ShowError(fmt.Errorf(tr("连接失败: %w"), err), cd.window)
		} else {
			showNotice(cd.window, tr("连接测试通过"), fmt.Sprintf(tr("已连通 %s:%d"), conn.Host, conn.Port), noticeSuccess)
		}
	})

	cancelBtn := widget.NewButton(tr("取消"), func() {
		dlg.Hide()
	})

	deleteBtn := widget.NewButton(tr("删除连接"), func() {
		dialog.ShowConfirm(tr("删除连接"), fmt.Sprintf(tr("确定要删除连接 %q 吗？"), name.Text), func(ok bool) {
			if !ok {
				return
			}
			if err := Backend().DeleteConnection(connID); err != nil {
				dialog.ShowError(err, cd.window)
				return
			}
			if cd.onSaved != nil {
				cd.onSaved()
			}
			dlg.Hide()
		}, cd.window)
	})
	deleteBtn.Importance = widget.DangerImportance
	if isNew {
		deleteBtn.Hidden = true
	}

	dlg = dialog.NewForm(title, "", "", formItems, func(_ bool) {}, cd.window)

	form := widget.NewForm(formItems...)
	form.Resize(fyne.NewSize(460, 420))

	buttons := container.NewHBox(
		saveBtn, testBtn, cancelBtn, deleteBtn,
	)

	content := container.NewBorder(
		nil, buttons, nil, nil,
		container.NewScroll(form),
	)

	custom := dialog.NewCustomWithoutButtons(title, content, cd.window)
	custom.Resize(fyne.NewSize(500, 560))
	dlg = custom
	dlg.Show()
}

func (cd *ConnectionDialog) showNewFolder() {
	name := widget.NewEntry()
	colorSelect := newColorSelect("")

	items := []*widget.FormItem{
		{Text: tr("分组名称"), Widget: name},
		{Text: tr("标识颜色"), Widget: colorSelect.Object()},
	}
	dlg := dialog.NewForm(tr("新建分组"), tr("创建"), tr("取消"), items, func(ok bool) {
		if !ok {
			return
		}
		if name.Text == "" {
			dialog.ShowInformation(tr("提示"), tr("名称不能为空"), cd.window)
			return
		}
		f := config.Folder{Name: name.Text, Color: colorSelect.Value()}
		f.GenID()
		if err := Backend().SaveFolder(f); err != nil {
			dialog.ShowError(err, cd.window)
			return
		}
		if cd.onSaved != nil {
			cd.onSaved()
		}
	}, cd.window)
	dlg.Resize(fyne.NewSize(360, 180))
	dlg.Show()
}