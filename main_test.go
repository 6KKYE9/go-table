package main

import (
	"strings"
	"testing"
)

func TestDisplayWidth(t *testing.T) {
	if got := displayWidth("abc"); got != 3 {
		t.Fatalf("displayWidth(abc) = %d, want 3", got)
	}
	if got := displayWidth("中文"); got != 4 {
		t.Fatalf("displayWidth(中文) = %d, want 4", got)
	}
	// 全角字母/数字/标点按 2 宽（U+FF00 区）：6 个全角字符 = 12
	if got := displayWidth("ＡＢ１２（）"); got != 12 {
		t.Fatalf("displayWidth(全角) = %d, want 12", got)
	}
	// 混合：半角 + 全角
	if got := displayWidth("a中"); got != 3 {
		t.Fatalf("displayWidth(a中) = %d, want 3", got)
	}
	// emoji 按 2 宽
	if got := displayWidth("😀"); got != 2 {
		t.Fatalf("displayWidth(emoji) = %d, want 2", got)
	}
	// 拉丁扩展等普通字母仍按 1 宽（原 >0x2E7F 会误判）
	if got := displayWidth("éñü"); got != 3 {
		t.Fatalf("displayWidth(éñü) = %d, want 3", got)
	}
}

func TestPad(t *testing.T) {
	if got := pad("ab", 4); got != "ab  " {
		t.Fatalf("pad(ab,4) = %q, want %q", got, "ab  ")
	}
	// 中文宽度 2，pad 到 4 应补 2 空格
	if got := pad("中", 4); got != "中  " {
		t.Fatalf("pad(中,4) = %q, want %q", got, "中  ")
	}
}

func TestRenderBox(t *testing.T) {
	rows := [][]string{{"Name", "Age"}, {"Alice", "30"}, {"小明", "7"}}
	out := render(rows, "box")
	if !strings.Contains(out, "+") {
		t.Fatal("box 风格应含 + 框线")
	}
	if !strings.Contains(out, "Alice") || !strings.Contains(out, "小明") {
		t.Fatal("box 应含数据行")
	}
	// 表头与分隔线都存在
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) < 5 {
		t.Fatalf("box 行数异常: %d", len(lines))
	}
}

func TestRenderMD(t *testing.T) {
	rows := [][]string{{"A", "B"}, {"1", "2"}}
	out := render(rows, "md")
	if !strings.Contains(out, "| A | B |") {
		t.Fatalf("md 表头异常:\n%s", out)
	}
	if !strings.Contains(out, "|") || !strings.Contains(out, "-") {
		t.Fatal("md 应含分隔线")
	}
}

func TestRenderCompact(t *testing.T) {
	rows := [][]string{{"a", "b"}, {"cc", "d"}}
	out := render(rows, "compact")
	if strings.Contains(out, "|") || strings.Contains(out, "+") {
		t.Fatal("compact 不应含框线")
	}
	if !strings.Contains(out, "a") || !strings.Contains(out, "cc") {
		t.Fatal("compact 应含数据")
	}
}

func TestRenderMDWideAlign(t *testing.T) {
	// 全角字符出现时应按 2 宽，md 表头与分隔线列宽一致
	rows := [][]string{{"名前", "Age"}, {"太郎", "30"}}
	out := render(rows, "md")
	// 列宽应为 4（全角 2 字 = 4）和 3（Age）
	if !strings.Contains(out, "| 名前 | Age |") {
		t.Fatalf("md 表头对齐异常:\n%s", out)
	}
	// 分隔线为 :---: 居中形式，且第二列宽度(4)对应 5 个 -
	if !strings.Contains(out, "|:-----:") {
		t.Fatalf("md 分隔线异常:\n%s", out)
	}
}

func TestRenderEmpty(t *testing.T) {
	if out := render(nil, "box"); out != "（空表格）" {
		t.Fatalf("空表格输出异常: %q", out)
	}
}

func TestRenderUnevenColumns(t *testing.T) {
	rows := [][]string{{"h1", "h2", "h3"}, {"only"}}
	out := render(rows, "box")
	// 第二行只有 1 列，应补齐到 3 列且不 panic
	if !strings.Contains(out, "h1") {
		t.Fatal("uneven 渲染异常")
	}
}
