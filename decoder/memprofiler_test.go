package decoder

import (
	"strconv"
	"strings"
	"testing"
)

func FuzzStringIntegerAccounting(f *testing.F) {
	for _, s := range []string{
		"", "0", "+1", "-2", " 1", "++1",
		"9223372036854775807", "9223372036854775808",
		"-9223372036854775808", "-9223372036854775809",
		"100000000000000000000", "+0000000000000000000001", "-0009223372036854775808",
		strings.Repeat("0", 4096), strings.Repeat("\x00", 4096),
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var m MemProfiler
		_, err := strconv.ParseInt(s, 10, 64)
		wantLen := uint64(len(s))
		if err == nil {
			wantLen = 8
		}
		if got := m.ElemLen([]byte(s)); got != wantLen {
			t.Fatalf("ElemLen = %d, want %d", got, wantLen)
		}
		if got := m.SizeofString([]byte(s)); (got == 0) != (err == nil) {
			t.Fatalf("SizeofString = %d, ParseInt error = %v", got, err)
		}
	})
}

func BenchmarkStringAccounting(b *testing.B) {
	for _, tc := range []struct {
		name  string
		value []byte
	}{
		{"Binary4KiB", make([]byte, 4096)},
		{"Integer", []byte("123456789")},
		{"Text", []byte("example:cache:key")},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var m MemProfiler
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				m.SizeofString(tc.value)
				m.ElemLen(tc.value)
			}
		})
	}
}
