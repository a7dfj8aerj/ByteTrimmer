package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const defaultSkipBytes int64 = 8390

func defaultOutput(path string) string {
	ext := filepath.Ext(path)
	return path[:len(path)-len(ext)] + "_trimmed" + ext
}

func trimFile(src, dst string, skipBytes int64, progress func(done, total int64)) (int64, error) {
	if skipBytes < 0 {
		return 0, fmt.Errorf("bytes to remove cannot be negative")
	}
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, fmt.Errorf("select a regular file")
	}
	if info.Size() < skipBytes {
		return 0, fmt.Errorf("file is only %d bytes; at least %d bytes are required", info.Size(), skipBytes)
	}
	check := func() error {
		outInfo, e := os.Stat(dst)
		if e == nil {
			if os.SameFile(info, outInfo) {
				return fmt.Errorf("output must not be the original file")
			}
			return fmt.Errorf("output already exists")
		}
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		return nil
	}
	if err = check(); err != nil {
		return 0, err
	}
	if _, err = in.Seek(skipBytes, io.SeekStart); err != nil {
		return 0, err
	}
	out, err := os.CreateTemp(filepath.Dir(dst), ".byte-trimmer-*")
	if err != nil {
		return 0, err
	}
	tmp := out.Name()
	defer os.Remove(tmp)
	defer out.Close()
	total := info.Size() - skipBytes
	var done int64
	buf := make([]byte, 4*1024*1024)
	if progress != nil {
		progress(0, total)
	}
	for done < total {
		count := int64(len(buf))
		if total-done < count {
			count = total - done
		}
		n, e := io.ReadFull(in, buf[:int(count)])
		if e != nil {
			return done, e
		}
		w, e := out.Write(buf[:n])
		done += int64(w)
		if e != nil {
			return done, e
		}
		if w != n {
			return done, io.ErrShortWrite
		}
		if progress != nil {
			progress(done, total)
		}
	}
	finalInfo, err := in.Stat()
	if err != nil {
		return done, err
	}
	if finalInfo.Size() != info.Size() || !finalInfo.ModTime().Equal(info.ModTime()) {
		return done, fmt.Errorf("source changed while copying")
	}
	if err = out.Sync(); err != nil {
		return done, err
	}
	if err = out.Close(); err != nil {
		return done, err
	}
	if err = check(); err != nil {
		return done, err
	}
	if err = publishFile(tmp, dst); err != nil {
		return done, err
	}
	return done, nil
}
