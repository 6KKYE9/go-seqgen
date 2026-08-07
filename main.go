package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"go-seqgen/internal/seq"
)

func run() error {
	dateFmt := flag.String("date-fmt", "2006-01-02", "日期输出格式")
	padWidth := flag.Int("pad", 0, "数字补零宽度")
	padChar := flag.String("pad-char", "0", "补位字符")
	alphaWrap := flag.Bool("wrap", false, "字母超过 z 时回到 a")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		return fmt.Errorf("子命令: num | alpha | date")
	}

	switch args[0] {
	case "num":
		if len(args) < 3 {
			return fmt.Errorf("num 需要 START END [STEP]")
		}
		var start, end, step int
		fmt.Sscanf(args[1], "%d", &start)
		fmt.Sscanf(args[2], "%d", &end)
		step = 1
		if len(args) >= 4 {
			fmt.Sscanf(args[3], "%d", &step)
		}

		nums := seq.Num(start, end, step)
		if nums == nil {
			return fmt.Errorf("步长必须 > 0")
		}

		if *padWidth > 0 {
			for _, s := range seq.Pad(nums, *padWidth, (*padChar)[0]) {
				fmt.Println(s)
			}
		} else {
			for _, n := range nums {
				fmt.Println(n)
			}
		}

	case "alpha":
		if len(args) < 3 {
			return fmt.Errorf("alpha 需要 START LEN")
		}
		if len(args[1]) != 1 {
			return fmt.Errorf("START 是单个字母")
		}
		start := args[1][0]
		var length int
		fmt.Sscanf(args[2], "%d", &length)

		for _, s := range seq.Alpha(start, length, *alphaWrap) {
			fmt.Println(s)
		}

	case "date":
		if len(args) < 3 {
			return fmt.Errorf("date 需要 START END [STEP]")
		}
		start, err := time.Parse("2006-01-02", args[1])
		if err != nil {
			return fmt.Errorf("START 格式不对，要 YYYY-MM-DD")
		}
		end, err := time.Parse("2006-01-02", args[2])
		if err != nil {
			return fmt.Errorf("END 格式不对，要 YYYY-MM-DD")
		}
		step := 1
		if len(args) >= 4 {
			fmt.Sscanf(args[3], "%d", &step)
		}

		dates := seq.Date(start, end, step)
		if dates == nil {
			return fmt.Errorf("步长必须 > 0")
		}
		// 内部固定用 2006-01-02 计算，这里只做格式化覆写
		for _, d := range dates {
			t, _ := time.Parse("2006-01-02", d)
			fmt.Println(t.Format(*dateFmt))
		}

	default:
		return fmt.Errorf("未知子命令 %q，可用 num/alpha/date", args[0])
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
