package fyneapp

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func newTestNode() (*treeNodeWidget, *[]widget.TreeNodeID, *[]widget.TreeNodeID) {
	var taps []widget.TreeNodeID
	var doubleTaps []widget.TreeNodeID
	n := newTreeNodeWidget(
		func(id widget.TreeNodeID, pos fyne.Position) {},
		func(id widget.TreeNodeID) { taps = append(taps, id) },
		func(id widget.TreeNodeID) { doubleTaps = append(doubleTaps, id) },
		func(source widget.TreeNodeID, pos fyne.Position) {},
		func(source widget.TreeNodeID, pos fyne.Position) {},
	)
	return n, &taps, &doubleTaps
}

func TestIsDoubleTapNode(t *testing.T) {
	cases := []struct {
		name string
		id   widget.TreeNodeID
		want bool
	}{
		{"表节点应参与双击判定", "tbl:c1:db1:orders", true},
		{"视图节点应参与双击判定", "view:c1:db1:v_orders", true},
		{"连接节点不应参与双击判定", "conn:c1", false},
		{"数据库节点不应参与双击判定", "db:c1:default", false},
		{"未知节点不应参与双击判定", "whatever:x", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isDoubleTapNode(c.id); got != c.want {
				t.Errorf("isDoubleTapNode(%q) = %v, want %v", c.id, got, c.want)
			}
		})
	}
}

func TestTreeNodeDoubleTap(t *testing.T) {
	tblID := widget.TreeNodeID("tbl:c1:db1:orders")

	t.Run("双击表节点只触发一次双击回调", func(t *testing.T) {
		n, taps, doubleTaps := newTestNode()
		n.SetNodeID(tblID, false)

		n.Tapped(&fyne.PointEvent{})
		n.Tapped(&fyne.PointEvent{})

		if len(*taps) != 1 {
			t.Errorf("首次单击执行选中, 第二次点击进入双击分支, 单击回调实际 %d 次", len(*taps))
		}
		if len(*doubleTaps) != 1 {
			t.Errorf("双击回调应只触发 1 次, 实际 %d 次", len(*doubleTaps))
		}
	})

	t.Run("超过间隔的两次点击不算双击", func(t *testing.T) {
		n, _, doubleTaps := newTestNode()
		n.SetNodeID(tblID, false)

		n.Tapped(&fyne.PointEvent{})
		n.lastTapTime = time.Now().Add(-2 * doubleTapInterval)
		n.Tapped(&fyne.PointEvent{})

		if len(*doubleTaps) != 0 {
			t.Errorf("超过双击窗口不应触发双击, 实际 %d 次", len(*doubleTaps))
		}
	})

	t.Run("切换节点后双击状态复位", func(t *testing.T) {
		n, _, doubleTaps := newTestNode()
		n.SetNodeID(tblID, false)

		n.Tapped(&fyne.PointEvent{})
		n.SetNodeID("tbl:c1:db2:users", false)
		n.Tapped(&fyne.PointEvent{})

		if len(*doubleTaps) != 0 {
			t.Errorf("不同节点不应连锁触发双击, 实际 %d 次", len(*doubleTaps))
		}
	})

	t.Run("连接节点单击立即响应且无双击", func(t *testing.T) {
		n, taps, doubleTaps := newTestNode()
		n.SetNodeID("conn:c1", true)

		n.Tapped(&fyne.PointEvent{})

		if len(*taps) != 1 {
			t.Errorf("连接节点单击应立即触发, 实际 %d 次", len(*taps))
		}
		if len(*doubleTaps) != 0 {
			t.Errorf("连接节点不应触发双击, 实际 %d 次", len(*doubleTaps))
		}
	})
}

func TestTreeNodeStatusDot(t *testing.T) {
	t.Run("渲染器创建前设置颜色会记录状态", func(t *testing.T) {
		n, _, _ := newTestNode()
		n.SetStatusDot(connColorConnected)
		if !n.dotVisible {
			t.Error("设置颜色后圆点应可见")
		}
		if n.dotColor != connColorConnected {
			t.Errorf("圆点颜色应记录为已连接色, 实际 %v", n.dotColor)
		}
	})

	t.Run("传 nil 隐藏圆点", func(t *testing.T) {
		n, _, _ := newTestNode()
		n.SetStatusDot(connColorConnected)
		n.SetStatusDot(nil)
		if n.dotVisible {
			t.Error("传 nil 后圆点应隐藏")
		}
		if n.dotColor != nil {
			t.Errorf("传 nil 后颜色应清空, 实际 %v", n.dotColor)
		}
	})
}
