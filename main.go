// go-table 是一个零依赖的命令行表格美化工具。
// 从 CSV（-file）或标准输入读取数据，按列对齐渲染成整齐的表格，
// 支持 markdown / 简单框线 / 紧凑三种风格。
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// render 根据风格把行渲染成表格文本。
// style: "box"（默认，带框线）、"md"（markdown）、"compact"（仅对齐空格）。
func render(rows [][]string, style string) string {
	if len(rows) == 0 {
		return "（空表格）"
	}
	cols := 0
	for _, r := range rows {
		if len(r) > cols {
			cols = len(r)
		}
	}
	// 补齐每行到 cols 列
	norm := make([][]string, len(rows))
	for i, r := range rows {
		row := make([]string, cols)
		copy(row, r)
		for j := len(r); j < cols; j++ {
			row[j] = ""
		}
		norm[i] = row
	}
	widths := make([]int, cols)
	for _, r := range norm {
		for j, c := range r {
			w := displayWidth(c)
			if w > widths[j] {
				widths[j] = w
			}
		}
	}
	var sb strings.Builder
	switch style {
	case "md":
		writeMD(&sb, norm, widths)
	case "compact":
		writeCompact(&sb, norm, widths)
	default:
		writeBox(&sb, norm, widths)
	}
	return sb.String()
}

// displayWidth 计算字符串显示宽度（中文按 2 计）。
func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if r > 0x2E7F { // 粗略：CJK 及全角字符算 2
			w += 2
		} else {
			w++
		}
	}
	return w
}

// pad 右侧补空格到指定显示宽度。
func pad(s string, width int) string {
	w := displayWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func writeBox(sb *strings.Builder, rows [][]string, widths []int) {
	sep := func() string {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = strings.Repeat("-", w+2)
		}
		return "+" + strings.Join(parts, "+") + "+"
	}
	line := func(r []string) string {
		parts := make([]string, len(r))
		for i, c := range r {
			parts[i] = " " + pad(c, widths[i]) + " "
		}
		return "|" + strings.Join(parts, "|") + "|"
	}
	sb.WriteString(sep())
	sb.WriteByte('\n')
	sb.WriteString(line(rows[0]))
	sb.WriteByte('\n')
	sb.WriteString(sep())
	sb.WriteByte('\n')
	for _, r := range rows[1:] {
		sb.WriteString(line(r))
		sb.WriteByte('\n')
	}
	sb.WriteString(sep())
}

func writeMD(sb *strings.Builder, rows [][]string, widths []int) {
	line := func(r []string, isHeader bool) string {
		parts := make([]string, len(r))
		for i, c := range r {
			if isHeader {
				parts[i] = " " + pad(c, widths[i]) + " "
			} else {
				parts[i] = " " + pad(c, widths[i]) + " "
			}
		}
		return "|" + strings.Join(parts, "|") + "|"
	}
	align := func() string {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = ":" + strings.Repeat("-", w+1) + ":"
		}
		return "|" + strings.Join(parts, "|") + "|"
	}
	sb.WriteString(line(rows[0], true))
	sb.WriteByte('\n')
	sb.WriteString(align())
	sb.WriteByte('\n')
	for _, r := range rows[1:] {
		sb.WriteString(line(r, false))
		sb.WriteByte('\n')
	}
}

func writeCompact(sb *strings.Builder, rows [][]string, widths []int) {
	for _, r := range rows {
		parts := make([]string, len(r))
		for i, c := range r {
			parts[i] = pad(c, widths[i])
		}
		sb.WriteString(strings.Join(parts, "  "))
		sb.WriteByte('\n')
	}
}

// readRows 从文件或 stdin 读取 CSV 行。
func readRows(path string) ([][]string, error) {
	var r io.Reader = os.Stdin
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // 允许不等长
	return cr.ReadAll()
}

func usage() {
	fmt.Print(`go-table 表格美化工具

用法:
  cat data.csv | go-table
  go-table -file data.csv -style box
  go-table -file data.csv -style md

选项:
  -file   输入 CSV 文件（缺省读 stdin）
  -style  输出风格：box（默认）| md（markdown）| compact
`)
}

func main() {
	file := flag.String("file", "", "输入 CSV 文件，缺省读标准输入")
	style := flag.String("style", "box", "风格：box | md | compact")
	flag.Usage = usage
	flag.Parse()

	rows, err := readRows(*file)
	if err != nil {
		fmt.Println("读取失败:", err)
		os.Exit(1)
	}
	fmt.Print(render(rows, *style))
}
