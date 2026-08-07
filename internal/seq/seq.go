package seq

import (
	"fmt"
	"time"
)

// Num 生成数字序列 [start, end)，步长 step。
func Num(start, end, step int) []int {
	if step <= 0 {
		return nil
	}
	var out []int
	for i := start; i < end; i += step {
		out = append(out, i)
	}
	return out
}

// Alpha 生成字母序列，如 a-z。rangeLen 是范围长度，wrap 为真时超过 z 回到 a。
func Alpha(start byte, rangeLen int, wrap bool) []string {
	var out []string
	for i := 0; i < rangeLen; i++ {
		c := start + byte(i)
		if wrap {
			c = 'a' + (c-'a')%26
		}
		out = append(out, string(c))
	}
	return out
}

// Date 生成日期序列 [start, end)，步长 days。
func Date(start, end time.Time, step int) []string {
	if step <= 0 {
		return nil
	}
	var out []string
	for d := start; d.Before(end); d = d.AddDate(0, 0, step) {
		out = append(out, d.Format("2006-01-02"))
	}
	return out
}

// Pad 把数字序列补零到指定宽度。
func Pad(nums []int, width int, pad byte) []string {
	out := make([]string, len(nums))
	for i, n := range nums {
		s := fmt.Sprintf("%d", n)
		for len(s) < width {
			s = string(pad) + s
		}
		out[i] = s
	}
	return out
}
