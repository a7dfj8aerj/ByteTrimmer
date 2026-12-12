package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBatch(t *testing.T) {
	d := t.TempDir()
	data := append(bytes.Repeat([]byte{0xAA}, 8390), []byte("payload")...)
	for _, name := range []string{"one.sfv", "two.SFV", "other.txt", "sub/three.sfv", "trimmed/old.sfv"} {
		p := filepath.Join(d, name)
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, data, 0600); e != nil {
			t.Fatal(e)
		}
	}
	ext, e := extension("mkv", false)
	if e != nil || ext != ".mkv" {
		t.Fatal(ext, e)
	}
	filter, e := extension(".sfv", true)
	if e != nil {
		t.Fatal(e)
	}
	jobs, out, e := makeJobs(d, "", ext, filter, false)
	if e != nil || len(jobs) != 2 {
		t.Fatal(jobs, e)
	}
	if expected, err := filepath.EvalSymlinks(filepath.Join(d, "trimmed")); err != nil || !samePath(out, expected) {
		t.Fatalf("output directory = %q; expected %q; error = %v", out, expected, err)
	}
	jobs, _, e = makeJobs(d, "", ext, filter, true)
	if e != nil || len(jobs) != 3 {
		t.Fatal(jobs, e)
	}
	for _, j := range jobs {
		if e := os.MkdirAll(filepath.Dir(j.dst), 0755); e != nil {
			t.Fatal(e)
		}
		if n, e := trimFile(j.src, j.dst, defaultSkipBytes, nil); e != nil || n != 7 {
			t.Fatal(n, e)
		}
		b, e := os.ReadFile(j.dst)
		if e != nil || !bytes.Equal(b, []byte("payload")) {
			t.Fatal(b, e)
		}
		b, e = os.ReadFile(j.src)
		if e != nil || !bytes.Equal(b, data) {
			t.Fatal("source modified")
		}
		if _, e = trimFile(j.src, j.dst, defaultSkipBytes, nil); e == nil {
			t.Fatal("overwrite allowed")
		}
	}
	if _, _, e = makeJobs(d, d, ext, filter, true); e == nil {
		t.Fatal("source/output folder same")
	}
	if _, e = extension("../bad", false); e == nil {
		t.Fatal("invalid extension accepted")
	}
}

