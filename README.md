# go-table

零依赖的命令行表格美化工具，纯标准库实现。从 CSV（文件或管道）读取数据，按列对齐渲染成整齐表格。

## 功能

- 自动按列最大宽度对齐（中文按 2 宽处理）
- 三种风格：`box`（框线，默认）、`md`（markdown）、`compact`（紧凑空格）
- 从文件或标准输入读取，便于管道串联

## 安装

```bash
go build -o go-table .
```

## 用法

```bash
# 从管道读取
cat data.csv | go-table

# 从文件读取，markdown 风格
go-table -file data.csv -style md

# 紧凑风格
go-table -file data.csv -style compact
```

## 示例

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

## 选项

| 选项 | 说明 | 默认 |
|------|------|------|
| `-file` | 输入 CSV 文件，缺省读 stdin | 无 |
| `-style` | `box` \| `md` \| `compact` | `box` |

## 测试

```bash
go test ./...
```
