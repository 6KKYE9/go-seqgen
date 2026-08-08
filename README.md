# go-seqgen

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

生成数字、字母、日期序列。命令行管道友好，逐行输出。

## 用法

```
go-seqgen num 1 10                # 1 到 9
go-seqgen num 0 20 5              # 0 5 10 15，步长 5
go-seqgen num 1 100 1 --pad 3     # 001 002 ... 099
go-seqgen alpha a 10              # a b c d e f g h i j
go-seqgen alpha x 6 --wrap        # x y z a b c，超过 z 回到 a
go-seqgen date 2024-01-01 2024-01-10      # 每天一行
go-seqgen date 2024-01-01 2024-02-01 7   # 每周
go-seqgen date 2024-01-01 2024-01-10 --date-fmt "01/02"  # 自定义格式
```

## 子命令

| 命令 | 参数 | 说明 |
|------|------|------|
| `num` | START END [STEP] | 数字序列，左闭右开 |
| `alpha` | START LEN | 字母序列 |
| `date` | START END [STEP] | 日期序列，步长天 |

| 通用参数 | 说明 |
|----------|------|
| `--pad WIDTH` | 补零到指定宽度 |
| `--pad-char CHAR` | 补位字符，默认 0 |
| `--wrap` | alpha 时超过 z 回到 a |
| `--date-fmt` | 日期输出格式，默认 YYYY-MM-DD |
