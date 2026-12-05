package misc

import (
	"os"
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

/**
 * Returns a path for the root directory of this process where other files
 * such as an eval file will be looked up and loaded.
 *
 * The following items are used as a precednece order:
 *   1. GPSFISH64_HOME environment variable
 *      To allow an old 32-bit version to coexist and work on the same PC
 *   2. GPSFISH_HOME environment variable
 *   3. otherwise, the current directory
 */
func Gpsfish_home() string {
	home := "."
	if os.Getenv("GPSFISH64_HOME") != "" {
		home = os.Getenv("GPSFISH64_HOME")
	} else if os.Getenv("GPSFISH_HOME") != "" {
		home = os.Getenv("GPSFISH_HOME")
	}
	return home
}

// extern const std::string gpsfish_home();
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
