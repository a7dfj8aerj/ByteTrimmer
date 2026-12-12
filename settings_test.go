package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestParseByteCount(t *testing.T) {
	for _, tc := range []struct {
		s string
		n int64
	}{{"8390", 8390}, {"0", 0}, {" 4096 ", 4096}, {"9223372036854775807", 9223372036854775807}} {
		n, e := parseByteCount(tc.s)
		if e != nil || n != tc.n {
			t.Fatal(tc, n, e)
		}
	}
	for _, s := range []string{"", "-1", "8.5", "8,390", "abc", "9223372036854775808", "+1"} {
		if _, e := parseByteCount(s); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}
func TestCustomTrim(t *testing.T) {
	data := []byte("0123456789abcdefghijklmnopqrstuvwxyz")
	for _, n := range []int64{0, 1, 7, 36} {
		d := t.TempDir()
		src, dst := filepath.Join(d, "in.bin"), filepath.Join(d, "out.bin")
		if e := os.WriteFile(src, data, 0600); e != nil {
			t.Fatal(e)
		}
		got, e := trimFile(src, dst, n, nil)
		if e != nil || got != int64(len(data))-n {
			t.Fatal(got, e)
		}
		b, e := os.ReadFile(dst)
		if e != nil || !bytes.Equal(b, data[n:]) {
			t.Fatal(b, e)
		}
		b, e = os.ReadFile(src)
		if e != nil || !bytes.Equal(b, data) {
			t.Fatal("source changed")
		}
		for _, invalid := range []int64{-1, 37} {
			bad := filepath.Join(d, "bad.bin")
			if _, e := trimFile(src, bad, invalid, nil); e == nil {
				t.Fatal("invalid count accepted", invalid)
			}
			if _, e := os.Stat(bad); !os.IsNotExist(e) {
				t.Fatal("invalid output created")
			}
		}
	}
}
