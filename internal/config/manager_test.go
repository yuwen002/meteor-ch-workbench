package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRebuildOrphanFolders(t *testing.T) {
	cases := []struct {
		name      string
		folders   []Folder
		conns     []Connection
		wantConns []string
		wantNewF  int
		wantChg   bool
	}{
		{
			name:      "全部匹配不修改",
			folders:   []Folder{{ID: "f1", Name: "生产"}},
			conns:     []Connection{{ID: "c1", FolderID: "f1"}, {ID: "c2", FolderID: ""}},
			wantConns: []string{"f1", ""},
			wantNewF:  0,
			wantChg:   false,
		},
		{
			name:      "孤儿 folder_id 自动建文件夹",
			folders:   []Folder{{ID: "f1", Name: "生产"}},
			conns:     []Connection{{ID: "c1", FolderID: "f1"}, {ID: "c2", FolderID: "ghost"}, {ID: "c3", FolderID: ""}},
			wantConns: []string{"f1", "ghost", ""},
			wantNewF:  1,
			wantChg:   true,
		},
		{
			name:      "多个孤儿合并成一个文件夹",
			folders:   []Folder{},
			conns:     []Connection{{ID: "a", FolderID: "x"}, {ID: "b", FolderID: "x"}, {ID: "c", FolderID: "y"}},
			wantConns: []string{"x", "x", "y"},
			wantNewF:  2,
			wantChg:   true,
		},
		{
			name:      "空 FolderID 不触发创建",
			folders:   nil,
			conns:     []Connection{{ID: "c1", FolderID: "", Name: "根级"}},
			wantConns: []string{""},
			wantNewF:  0,
			wantChg:   false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			df := DataFile{Folders: c.folders, Connections: c.conns}
			got := rebuildOrphanFolders(&df)
			if got != c.wantChg {
				t.Fatalf("changed = %v, want %v", got, c.wantChg)
			}
			if len(df.Folders)-len(c.folders) != c.wantNewF {
				t.Fatalf("new folders = %d, want %d", len(df.Folders)-len(c.folders), c.wantNewF)
			}
			for i, wantFid := range c.wantConns {
				if df.Connections[i].FolderID != wantFid {
					t.Errorf("conn[%d].FolderID = %q, want %q", i, df.Connections[i].FolderID, wantFid)
				}
			}
		})
	}
}

func TestLoadAllAutoRebuildsOrphanFolders(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "connections.json")

	orphanJSON := map[string]any{
		"version": 1,
		"folders": []map[string]any{
			{"id": "aa0ac036640e733e1b95d37eac5498a4", "name": "test1"},
		},
		"connections": []map[string]any{
			{"id": "conn1", "folder_id": "973a0def0aa1aa2d", "name": "开发", "host": "10.0.0.1", "port": 28123, "protocol": "http", "user": "default", "password": "secret"},
			{"id": "conn2", "folder_id": "aa0ac036640e733e1b95d37eac5498a4", "name": "正常文件夹内", "host": "10.0.0.2", "port": 9000, "protocol": "native", "user": "default", "password": "secret"},
		},
	}
	raw, _ := json.MarshalIndent(orphanJSON, "", "  ")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	m := &Manager{path: path, dir: dir}

	data, err := m.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Connections) != 2 {
		t.Fatalf("want 2 conns, got %d", len(data.Connections))
	}
	if len(data.Folders) != 2 {
		t.Fatalf("want 2 folders (test1 + rebuilt), got %d", len(data.Folders))
	}
	if data.Connections[0].FolderID != "973a0def0aa1aa2d" {
		t.Errorf("orphan folder_id should be preserved, got %q", data.Connections[0].FolderID)
	}
	if data.Connections[1].FolderID != "aa0ac036640e733e1b95d37eac5498a4" {
		t.Errorf("valid folder_id should be preserved, got %q", data.Connections[1].FolderID)
	}

	var hasRebuilt bool
	for _, f := range data.Folders {
		if f.ID == "973a0def0aa1aa2d" {
			hasRebuilt = true
			if f.Name != "分组（未命名）" {
				t.Errorf("rebuilt folder name = %q, want '分组（未命名）'", f.Name)
			}
		}
	}
	if !hasRebuilt {
		t.Error("orphan folder should have been rebuilt")
	}
}

func TestImportDataAlsoRebuildsOrphans(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "connections.json")

	m := &Manager{path: path, dir: dir}

	raw := `{
  "folders": [{"id": "keep", "name": "保留"}],
  "connections": [
    {"id": "a", "folder_id": "ghost", "name": "孤儿", "host": "h1", "port": 8123},
    {"id": "b", "folder_id": "keep", "name": "正常", "host": "h2", "port": 8123}
  ]
}`
	if err := m.ImportData(raw); err != nil {
		t.Fatal(err)
	}

	conns, err := m.ListConnections()
	if err != nil {
		t.Fatal(err)
	}
	if conns[0].FolderID != "ghost" {
		t.Errorf("import: orphan folder_id not preserved, got %q", conns[0].FolderID)
	}
	if conns[1].FolderID != "keep" {
		t.Errorf("import: valid folder lost, got %q", conns[1].FolderID)
	}
	folders, err := m.ListFolders()
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 2 {
		t.Errorf("import: want 2 folders (keep + ghost), got %d", len(folders))
	}
}
func TestLoadAllStripsBOM(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "connections.json")
	json := "{\"folders\":[{\"id\":\"f1\",\"name\":\"分组\"}],\"connections\":[{\"id\":\"c1\",\"name\":\"conn1\",\"folder_id\":\"f1\",\"host\":\"h\",\"port\":9000,\"protocol\":\"http\",\"user\":\"u\",\"password\":\"p\"}]}"
	withBOM := []byte{0xEF, 0xBB, 0xBF}
	withBOM = append(withBOM, []byte(json)...)
	if err := os.WriteFile(path, withBOM, 0o644); err != nil {
		t.Fatal(err)
	}
	m := &Manager{path: path, dir: dir}
	df, err := m.LoadAll()
	if err != nil {
		t.Fatalf("LoadAll with BOM should not fail: %v", err)
	}
	if len(df.Folders) != 1 || df.Folders[0].ID != "f1" {
		t.Errorf("want 1 folder f1, got %+v", df.Folders)
	}
	if len(df.Connections) != 1 || df.Connections[0].ID != "c1" {
		t.Errorf("want 1 conn c1, got %+v", df.Connections)
	}
}

func TestImportDataStripsBOM(t *testing.T) {
	dir := t.TempDir()
	m := &Manager{path: filepath.Join(dir, "connections.json"), dir: dir}
	jsonWithBOM := "\xEF\xBB\xBF{\"folders\":[{\"id\":\"f1\",\"name\":\"分组\"}],\"connections\":[{\"id\":\"c1\",\"name\":\"conn1\",\"folder_id\":\"f1\",\"host\":\"h\",\"port\":9000,\"protocol\":\"http\",\"user\":\"u\",\"password\":\"p\"}]}"
	err := m.ImportData(jsonWithBOM)
	if err != nil {
		t.Fatalf("ImportData with BOM should not fail: %v", err)
	}
	df, err := m.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(df.Folders) != 1 || df.Folders[0].ID != "f1" {
		t.Errorf("want 1 folder f1, got %+v", df.Folders)
	}
}
func TestFolderAndConnectionColorRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "connections.json")
	m := &Manager{path: path, dir: dir}

	if err := m.SaveFolder(Folder{ID: "f1", Name: "生产", Color: "#D93025"}); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveConnection(Connection{
		ID:       "c1",
		FolderID: "f1",
		Name:     "继承分组色",
		Host:     "10.0.0.1",
		Port:     9000,
		Protocol: "native",
		User:     "default",
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveConnection(Connection{
		ID:       "c2",
		FolderID: "f1",
		Name:     "自身覆盖色",
		Host:     "10.0.0.2",
		Port:     9000,
		Protocol: "native",
		User:     "default",
		Color:    "#2EA043",
	}); err != nil {
		t.Fatal(err)
	}

	data, err := m.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if data.Folders[0].Color != "#D93025" {
		t.Errorf("folder color = %q, want #D93025", data.Folders[0].Color)
	}
	for _, c := range data.Connections {
		switch c.ID {
		case "c1":
			if c.Color != "" {
				t.Errorf("c1 color should stay empty (inherit), got %q", c.Color)
			}
		case "c2":
			if c.Color != "#2EA043" {
				t.Errorf("c2 color = %q, want #2EA043", c.Color)
			}
		}
	}
}

func TestFolderColorOmittedWhenEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "connections.json")
	m := &Manager{path: path, dir: dir}

	if err := m.SaveFolder(Folder{ID: "f1", Name: "无颜色"}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(`"color"`)) {
		t.Errorf("empty color should be omitted by omitempty, file:\n%s", raw)
	}
}