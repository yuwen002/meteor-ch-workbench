package fyneapp

import (
	"sync"

	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// maximizedTolerance 是判定「铺满工作区」时允许的像素误差。
// 窗口边框与工作区之间常有几个像素的系统留白，比例计算也会带来取整误差。
const maximizedTolerance float32 = 2

// isMaximizedSize 判断给定画布尺寸是否已经铺满当前显示器的可用工作区。
// 作为拿不到原生句柄时的兜底判定；工作区取不到时返回 false，避免误判。
func isMaximizedSize(size fyne.Size) bool {
	return sizeFillsArea(size, workAreaSize())
}

// sizeFillsArea 判断 size 是否已铺满 area（允许边框造成的少量误差）。
func sizeFillsArea(size, area fyne.Size) bool {
	if area.Width <= 0 || area.Height <= 0 {
		return false
	}
	return size.Width >= area.Width-maximizedTolerance && size.Height >= area.Height-maximizedTolerance
}

// workAreaSize 返回主显示器扣掉任务栏后的可用区域（Fyne 逻辑像素）。
func workAreaSize() fyne.Size {
	ensureGLFW()
	monitor := glfw.GetPrimaryMonitor()
	if monitor == nil {
		return fyne.Size{}
	}
	_, _, width, height := monitor.GetWorkarea()
	scale, _ := monitor.GetContentScale()
	if scale <= 0 {
		scale = 1
	}
	return fyne.NewSize(float32(width)/scale, float32(height)/scale)
}

var glfwInitOnce sync.Once

// ensureGLFW 保证 GLFW 已完成初始化，之后才能查询显示器信息。
func ensureGLFW() {
	glfwInitOnce.Do(func() { _ = glfw.Init() })
}
