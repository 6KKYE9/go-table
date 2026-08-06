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
