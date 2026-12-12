package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestTrim(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source.bin")
	dst := filepath.Join(d, "result.bin")
	data := make([]byte, 5*1024*1024+8390)
	for i := range data {
		data[i] = byte(i % 251)
	}
	if e := os.WriteFile(src, data, 0600); e != nil {
		t.Fatal(e)
	}
	n, e := trimFile(src, dst, defaultSkipBytes, nil)
	if e != nil || n != int64(len(data))-8390 {
		t.Fatal(n, e)
	}
	got, e := os.ReadFile(dst)
	if e != nil || !bytes.Equal(got, data[8390:]) {
		t.Fatal("output differs")
	}
	original, _ := os.ReadFile(src)
	if !bytes.Equal(original, data) {
		t.Fatal("source altered")
	}
	if _, e := trimFile(src, src, defaultSkipBytes, nil); e == nil {
		t.Fatal("same source permitted")
	}
	if e := os.WriteFile(src, data[:8389], 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := trimFile(src, dst, defaultSkipBytes, nil); e == nil {
		t.Fatal("short input permitted")
	}
	if e := os.WriteFile(src, data[:8390], 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := trimFile(src, dst, defaultSkipBytes, nil); e == nil {
		t.Fatal("existing output overwritten")
	}
	if n, e := trimFile(src, filepath.Join(d, "empty.bin"), defaultSkipBytes, nil); e != nil || n != 0 {
		t.Fatal(n, e)
	}
}
