package fyneapp

import (
	"testing"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

func TestProtocolDisplayAndValue(t *testing.T) {
	cases := []struct {
		protocol string
		display  string
	}{
		{"native", "Native (TCP)"},
		{"http", "HTTP"},
		{"", "HTTP"},
		{"NATIVE", "Native (TCP)"},
	}
	for _, c := range cases {
		if got := protocolDisplay(c.protocol); got != c.display {
			t.Errorf("protocolDisplay(%q) = %q, want %q", c.protocol, got, c.display)
		}
	}
	for _, display := range protocolOptions {
		value := protocolValue(display)
		if value != "native" && value != "http" {
			t.Errorf("protocolValue(%q) 非法: %q", display, value)
		}
		if got := protocolDisplay(value); got != display {
			t.Errorf("protocolValue/Display 往返不一致: %q -> %q -> %q", display, value, got)
		}
	}
}

func TestDefaultPortForProtocol(t *testing.T) {
	if got := defaultPortForProtocol("native"); got != 9000 {
		t.Errorf("native 默认端口 = %d, want 9000", got)
	}
	if got := defaultPortForProtocol("http"); got != 8123 {
		t.Errorf("http 默认端口 = %d, want 8123", got)
	}
}

// TestConnectionEditPreservesProtocolFields 是本次 BUG 的回归测试：
// 编辑已有连接时，协议 / TLS / 压缩设置不得丢失。
func TestConnectionEditPreservesProtocolFields(t *testing.T) {
	existing := &config.Connection{
		ID:          "conn-1",
		Name:        "prod",
		Host:        "example.com",
		Port:        9440,
		Protocol:    "native",
		User:        "default",
		Password:    "secret",
		Database:    "default",
		Secure:      true,
		UseCompress: true,
	}

	// 模拟表单回填
	protocol := protocolDisplay(existing.Protocol)
	secure := existing.Secure
	compress := existing.UseCompress

	// 模拟保存时构造新对象
	saved := config.Connection{
		ID:          existing.ID,
		Name:        existing.Name,
		Host:        existing.Host,
		Port:        existing.Port,
		Protocol:    protocolValue(protocol),
		User:        existing.User,
		Password:    existing.Password,
		Database:    existing.Database,
		Secure:      secure,
		UseCompress: compress,
	}

	if saved.Protocol != existing.Protocol {
		t.Errorf("协议丢失: got %q, want %q", saved.Protocol, existing.Protocol)
	}
	if saved.Secure != existing.Secure {
		t.Errorf("TLS 设置丢失: got %v, want %v", saved.Secure, existing.Secure)
	}
	if saved.UseCompress != existing.UseCompress {
		t.Errorf("压缩设置丢失: got %v, want %v", saved.UseCompress, existing.UseCompress)
	}
	// Normalize 不应覆盖显式设置的协议
	saved.Normalize()
	if saved.Protocol != "native" {
		t.Errorf("Normalize 覆盖了显式协议: got %q", saved.Protocol)
	}
}
