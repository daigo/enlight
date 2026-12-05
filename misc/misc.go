package misc

import (
	"time"
	"unicode/utf8"
)

func BoolToInt(b bool) int {
	if b {
		return 1
	} else {
		return 0
	}
}

func BoolToUint64(b bool) uint64 {
	if b {
		return 1
	} else {
		return 0
	}
}

func IntToBool(i int) bool {
	return i != 0
}

func Abs(a int) int {
	if a >= 0 {
		return a
	} else {
		return -a
	}
}

func MaxInt(a, b int) int {
	if a >= b {
		return a
	} else {
		return b
	}
}

func MaxUInt(a, b uint) uint {
	if a >= b {
		return a
	} else {
		return b
	}
}

func MaxDuration(a, b time.Duration) time.Duration {
	if a >= b {
		return a
	} else {
		return b
	}
}

func MinInt(a, b int) int {
	if a <= b {
		return a
	} else {
		return b
	}
}

func MinDuration(a, b time.Duration) time.Duration {
	if a <= b {
		return a
	} else {
		return b
	}
}

func AbsInt(a int) uint {
	if a >= 0 {
		return uint(a)
	} else {
		return uint(-a)
	}
}

func AbsDiff(a, b int) uint {
	if a >= b {
		return uint(a - b)
	} else {
		return uint(b - a)
	}
}

func ReverseString(s string) string {
	o := make([]rune, utf8.RuneCountInString(s))
	i := len(o)
	for _, c := range s {
		i--
		o[i] = c
	}
	return string(o)
}

func IfElseInt(cond bool, a, b int) int {
	if cond {
		return a
	} else {
		return b
	}
}

func IfElseFloat64(cond bool, a, b float64) float64 {
	if cond {
		return a
	} else {
		return b
	}
}

func FillInt(slice []int, v int) {
	for i := range slice {
		slice[i] = v
	}
}

func FillUint8(slice []uint8, v uint8) {
	for i := range slice {
		slice[i] = v
	}
}

// misc.h
// extern const std::string engine_name();
// extern const std::string engine_authors();

// extern int get_system_time();
// extern int cpu_count();
// extern int input_available();
// extern void prefetch(char* addr);
//
// extern void dbg_hit_on(bool b);
// extern void dbg_hit_on_c(bool c, bool b);
// extern void dbg_before();
// extern void dbg_after();
// extern void dbg_mean_of(int v);
// extern void dbg_print_hit_rate();
// extern void dbg_print_mean();
//
// extern std::string printBinary(uint64_t v);

/* vim: set ts=4 sw=4 ft=go : */
