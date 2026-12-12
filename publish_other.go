//go:build !windows

package main

import "os"

func publishFile(src, dst string) error { return os.Link(src, dst) }
