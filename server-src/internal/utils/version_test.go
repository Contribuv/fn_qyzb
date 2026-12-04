package utils

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// 验证 version 模板函数能被模板正确解析并输出 AppVersion
func TestVersionTemplateFunc(t *testing.T) {
	tmpl := LoadTemplates(filepath.Join("..", "..", "templates"))
	if tmpl == nil {
		t.Fatal("模板加载失败")
	}

	cases := []struct{ name, expect string }{
		{"base.html", "common.css?v=" + AppVersion},
		{"room/login.html", "logo.png?v=" + AppVersion},
		{"gateway/index.html", "gateway.css?v=" + AppVersion},
	}

	for _, c := range cases {
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, c.name, map[string]interface{}{"prefix": "/fn_qyzb", "appName": "千盈助播"}); err != nil {
			t.Fatalf("模板 %s 渲染失败: %v", c.name, err)
		}
		if !strings.Contains(buf.String(), c.expect) {
			t.Fatalf("模板 %s 未包含 %q，渲染结果: %s", c.name, c.expect, buf.String())
		}
	}
}
