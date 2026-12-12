package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type job struct{ src, dst string }

func extension(s string, optional bool) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" && optional {
		return "", nil
	}
	s = strings.TrimPrefix(s, ".")
	if s == "" || strings.ContainsAny(s, ".<>:\"/\\|?* \t\r\n") {
		return "", fmt.Errorf("enter an extension such as mkv or .mkv (one extension only)")
	}
	for _, r := range s {
		if r < 32 {
			return "", fmt.Errorf("invalid extension")
		}
	}
	return "." + s, nil
}
func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }
func makeJobs(source, output, ext, filter string, recursive bool) ([]job, string, error) {
	src, e := filepath.Abs(source)
	if e != nil {
		return nil, "", e
	}
	info, e := os.Stat(src)
	if e != nil {
		return nil, "", e
	}
	src, e = filepath.EvalSymlinks(src)
	if e != nil {
		return nil, "", e
	}
	base := filepath.Dir(src)
	if info.IsDir() {
		base = src
	}
	if output == "" {
		output = filepath.Join(base, "trimmed")
	}
	output, e = filepath.Abs(output)
	if e != nil {
		return nil, "", e
	}
	if resolved, err := filepath.EvalSymlinks(output); err == nil {
		output = resolved
	}
	if info.IsDir() && samePath(src, output) {
		return nil, "", fmt.Errorf("choose a different output folder")
	}
	var jobs []job
	add := func(p, rel string) {
		if filter != "" && !strings.EqualFold(filepath.Ext(p), filter) {
			return
		}
		old := filepath.Ext(rel)
		name := rel[:len(rel)-len(old)] + ext
		jobs = append(jobs, job{p, filepath.Join(output, name)})
	}
	if !info.IsDir() {
		if !info.Mode().IsRegular() {
			return nil, "", fmt.Errorf("select a regular file or folder")
		}
		add(src, filepath.Base(src))
		return jobs, output, nil
	}
	e = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != src && (samePath(p, output) || !recursive) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		add(p, rel)
		return nil
	})
	return jobs, output, e
}
