package seq

import (
	"reflect"
	"testing"
	"time"
)

func TestNum(t *testing.T) {
	got := Num(1, 5, 1)
	want := []int{1, 2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Num(1,5,1) = %v, want %v", got, want)
	}
}

func TestNumStep(t *testing.T) {
	got := Num(0, 10, 3)
	want := []int{0, 3, 6, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Num(0,10,3) = %v, want %v", got, want)
	}
}

// start >= end 时返回空
func TestNumEmpty(t *testing.T) {
	if got := Num(5, 3, 1); len(got) != 0 {
		t.Fatal("start>=end 应返回空")
	}
}

// step <= 0 返回 nil
func TestNumStepZero(t *testing.T) {
	if got := Num(1, 5, 0); got != nil {
		t.Fatal("0 步长应返回 nil")
	}
}

func TestAlpha(t *testing.T) {
	got := Alpha('a', 5, false)
	want := []string{"a", "b", "c", "d", "e"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Alpha = %v, want %v", got, want)
	}
}

// 绕过 z 时回到 a
func TestAlphaWrap(t *testing.T) {
	got := Alpha('x', 6, true)
	want := []string{"x", "y", "z", "a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Alpha wrap = %v, want %v", got, want)
	}
}

func TestDate(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)
	got := Date(start, end, 1)
	want := []string{"2024-01-01", "2024-01-02", "2024-01-03", "2024-01-04"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Date = %v", got)
	}
}

func TestDateStep(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)
	got := Date(start, end, 3)
	want := []string{"2024-01-01", "2024-01-04", "2024-01-07"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Date step=3 = %v", got)
	}
}

func TestPad(t *testing.T) {
	got := Pad([]int{1, 10, 100}, 4, '0')
	want := []string{"0001", "0010", "0100"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Pad = %v", got)
	}
}

func TestPadShortFallback(t *testing.T) {
	// 宽度比数字短时原样输出，不截断
	got := Pad([]int{12345}, 3, '0')
	if got[0] != "12345" {
		t.Fatalf("短宽度不应截断: %s", got[0])
	}
}
