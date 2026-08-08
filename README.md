# go-table

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

把 CSV（文件或管道）按列对齐，渲染成整齐的表格。标准库实现，中文按 2 宽处理。

功能：

- 自动按列最大宽度对齐（CJK 及全角字符按 2 宽处理）
- 三种风格：`box`（框线，默认）、`md`（markdown）、`compact`（紧凑空格）
- 从文件或标准输入读取，便于管道串联

字符宽度说明：

- 默认按 Unicode 显示宽度判断双宽字符，覆盖 CJK 统一表意文字（含扩展 A）、
  日文假名、韩文音节、全角字母/数字/标点（U+FF00 区，如 `ＡＢ１２（）`）、
  全角符号及常见 emoji，均按 2 宽对齐；其余字符按 1 宽。
- 普通拉丁扩展字母（如 `éñü`）按 1 宽，不会被误判为双宽。

```bash
# 从管道读取
cat data.csv | go-table

# 从文件读取，markdown 风格
go-table -file data.csv -style md

# 紧凑风格
go-table -file data.csv -style compact
```

输入 `data.csv`：
```csv
Name,Age,City
Alice,30,Beijing
小明,7,上海
```

`go-table -file data.csv` 输出：
```text
+-------+-----+---------+
| Name  | Age | City    |
+-------+-----+---------+
| Alice | 30  | Beijing |
| 小明  | 7   | 上海    |
+-------+-----+---------+
```

选项：

| 选项 | 说明 | 默认 |
|------|------|------|
| `-file` | 输入 CSV 文件，缺省读 stdin | 无 |
| `-style` | `box` \| `md` \| `compact` | `box` |
