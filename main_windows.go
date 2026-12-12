package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user                                                                                                             = syscall.NewLazyDLL("user32.dll")
	shell                                                                                                            = syscall.NewLazyDLL("shell32.dll")
	ole                                                                                                              = syscall.NewLazyDLL("ole32.dll")
	kernel                                                                                                           = syscall.NewLazyDLL("kernel32.dll")
	gdi                                                                                                              = syscall.NewLazyDLL("gdi32.dll")
	comdlg                                                                                                           = syscall.NewLazyDLL("comdlg32.dll")
	create                                                                                                           = user.NewProc("CreateWindowExW")
	send                                                                                                             = user.NewProc("SendMessageW")
	setText                                                                                                          = user.NewProc("SetWindowTextW")
	getText                                                                                                          = user.NewProc("GetWindowTextW")
	getLength                                                                                                        = user.NewProc("GetWindowTextLengthW")
	enable                                                                                                           = user.NewProc("EnableWindow")
	def                                                                                                              = user.NewProc("DefWindowProcW")
	msgbox                                                                                                           = user.NewProc("MessageBoxW")
	peek                                                                                                             = user.NewProc("PeekMessageW")
	trans                                                                                                            = user.NewProc("TranslateMessage")
	dispatch                                                                                                         = user.NewProc("DispatchMessageW")
	update                                                                                                           = user.NewProc("UpdateWindow")
	mainWin, sourceBox, outputBox, extBox, filterBox, bytesBox, recurseBox, statusBox, progressLabel, font, instance uintptr
	controls                                                                                                         []uintptr
	busy                                                                                                             bool
)

// Use UTF16 pointers directly in syscalls so Go keeps the temporary strings alive.
func wide(s string) *uint16       { p, _ := syscall.UTF16PtrFromString(s); return p }
func textSet(h uintptr, s string) { setText.Call(h, uintptr(unsafe.Pointer(wide(s)))); update.Call(h) }
func textGet(h uintptr) string {
	n, _, _ := getLength.Call(h)
	b := make([]uint16, n+1)
	getText.Call(h, uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}
func msg(s string, flags uintptr) uintptr {
	r, _, _ := msgbox.Call(mainWin, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Byte Trimmer 8390"))), flags)
	return r
}
func child(class, caption string, style, ex uintptr, x, y, w, h, id int) uintptr {
	v, _, _ := create.Call(ex, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(caption))), style|0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), mainWin, uintptr(id), instance, 0)
	send.Call(v, 0x30, font, 1)
	return v
}
func label(s string, x, y, w int) uintptr { return child("STATIC", s, 0, 0, x, y, w, 20, 0) }
func edit(s string, x, y, w, id int) uintptr {
	v := child("EDIT", s, 0x10080, 0x200, x, y, w, 26, id)
	controls = append(controls, v)
	return v
}
func button(s string, x, y, w, id int) uintptr {
	v := child("BUTTON", s, 0x10000, 0, x, y, w, 28, id)
	controls = append(controls, v)
	return v
}

type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type message struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	X, Y           int32
	Private        uint32
}
type openFileName struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, FileExtension    uint16
	DefExt                       *uint16
	CustomData, Hook             uintptr
	TemplateName                 *uint16
	Reserved                     uintptr
	ReservedDWORD, FlagsEx       uint32
}
type browseInfo struct {
	Owner, Root        uintptr
	DisplayName, Title *uint16
	Flags              uint32
	Callback, Param    uintptr
	Image              int32
}

func chooseFile() string {
	b := make([]uint16, 32768)
	f := utf16.Encode([]rune("All files (*.*)\x00*.*\x00\x00"))
	o := openFileName{Owner: mainWin, File: &b[0], MaxFile: uint32(len(b)), Filter: &f[0], FilterIndex: 1, Title: wide("Select a source file"), Flags: 0x00080000 | 0x00001000 | 0x00000800 | 0x8 | 0x02000000}
	o.Size = uint32(unsafe.Sizeof(o))
	r, _, _ := comdlg.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(b)
	runtime.KeepAlive(f)
	runtime.KeepAlive(o)
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(b)
}
func chooseFolder(title string) string {
	display := make([]uint16, 260)
	path := make([]uint16, 32768)
	b := browseInfo{Owner: mainWin, DisplayName: &display[0], Title: wide(title), Flags: 0x1 | 0x40 | 0x10}
	pidl, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&b)))
	runtime.KeepAlive(b)
	if pidl == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(pidl)
	r, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(path)
}
func pump() {
	var m message
	for {
		r, _, _ := peek.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1)
		if r == 0 {
			return
		}
		trans.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
func settingsPath() string {
	d, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(d, "ByteTrimmer8390", "extension.txt")
}
func loadExt() string {
	b, e := os.ReadFile(settingsPath())
	if e == nil {
		if x, e := extension(string(b), false); e == nil {
			return x
		}
	}
	return ""
}
func saveExt(s string) {
	p := settingsPath()
	if p == "" {
		return
	}
	if os.MkdirAll(filepath.Dir(p), 0700) == nil {
		_ = os.WriteFile(p, []byte(s), 0600)
	}
}
func loadBytes() string {
	p := settingsPath()
	if p != "" {
		if b, e := os.ReadFile(filepath.Join(filepath.Dir(p), "bytes.txt")); e == nil {
			if n, e := parseByteCount(string(b)); e == nil {
				return fmt.Sprint(n)
			}
		}
	}
	return fmt.Sprint(defaultSkipBytes)
}
func saveBytes(n int64) {
	p := settingsPath()
	if p != "" && os.MkdirAll(filepath.Dir(p), 0700) == nil {
		_ = os.WriteFile(filepath.Join(filepath.Dir(p), "bytes.txt"), []byte(fmt.Sprint(n)), 0600)
	}
}
func run() {
	if busy {
		return
	}
	src := strings.TrimSpace(textGet(sourceBox))
	if src == "" {
		msg("Choose a file or folder first.", 0x30)
		return
	}
	ext, e := extension(textGet(extBox), false)
	if e != nil {
		msg(e.Error(), 0x30)
		return
	}
	filter, e := extension(textGet(filterBox), true)
	if e != nil {
		msg(e.Error(), 0x30)
		return
	}
	skipBytes, e := parseByteCount(textGet(bytesBox))
	if e != nil {
		msg(e.Error(), 0x30)
		return
	}
	r, _, _ := send.Call(recurseBox, 0xF0, 0, 0)
	busy = true
	for _, c := range controls {
		enable.Call(c, 0)
	}
	defer func() {
		busy = false
		for _, c := range controls {
			enable.Call(c, 1)
		}
	}()
	textSet(progressLabel, "Finding files...")
	textSet(statusBox, "")
	pump()
	jobs, out, e := makeJobs(src, strings.TrimSpace(textGet(outputBox)), ext, filter, r == 1)
	if e != nil {
		msg(e.Error(), 0x10)
		textSet(progressLabel, "Could not prepare files.")
		return
	}
	if len(jobs) == 0 {
		msg("No matching files found.", 0x30)
		textSet(progressLabel, "No matching files.")
		return
	}
	if msg(fmt.Sprintf("Remove the first %d bytes from %d file(s)?\n\nOutput: %s\nExtension: %s\n\nOriginals will not be changed. Existing outputs will be skipped.", skipBytes, len(jobs), out, ext), 0x24) != 6 {
		textSet(progressLabel, "Cancelled.")
		return
	}
	saveExt(ext)
	saveBytes(skipBytes)
	textSet(bytesBox, fmt.Sprint(skipBytes))
	textSet(extBox, ext)
	ok, skipped, failed := 0, 0, 0
	var notes []string
	note := func(s string) {
		if len(notes) < 100 {
			notes = append(notes, s)
		}
	}
	for i, j := range jobs {
		pump()
		textSet(progressLabel, fmt.Sprintf("File %d / %d: %s", i+1, len(jobs), filepath.Base(j.src)))
		if _, e := os.Lstat(j.dst); e == nil {
			skipped++
			note("SKIP (exists): " + j.dst)
			continue
		} else if !os.IsNotExist(e) {
			failed++
			note("ERROR: " + j.dst + ": " + e.Error())
			continue
		}
		info, e := os.Stat(j.src)
		if e != nil {
			failed++
			note("ERROR: " + j.src + ": " + e.Error())
			continue
		}
		if info.Size() < skipBytes {
			skipped++
			note(fmt.Sprintf("SKIP (under %d bytes): %s", skipBytes, j.src))
			continue
		}
		if e = os.MkdirAll(filepath.Dir(j.dst), 0755); e != nil {
			failed++
			note("ERROR: " + e.Error())
			continue
		}
		last := -1
		_, e = trimFile(j.src, j.dst, skipBytes, func(done, total int64) {
			pump()
			pct := 100
			if total > 0 {
				pct = int(float64(done) * 100 / float64(total))
			}
			if pct != last {
				last = pct
				textSet(progressLabel, fmt.Sprintf("File %d / %d   |   %d%%   |   %s", i+1, len(jobs), pct, filepath.Base(j.src)))
			}
		})
		if e != nil {
			failed++
			note("ERROR: " + j.src + ": " + e.Error())
		} else {
			ok++
		}
	}
	summary := fmt.Sprintf("Finished: %d processed, %d skipped, %d failed.", ok, skipped, failed)
	textSet(progressLabel, summary)
	textSet(statusBox, "Output: "+out+"\r\n"+summary+"\r\n"+strings.Join(notes, "\r\n"))
	if skipped+failed > len(notes) {
		textSet(statusBox, textGet(statusBox)+"\r\n(Additional messages omitted.)")
	}
	msg(summary+"\n\nOutput folder:\n"+out, 0x40)
}
func wnd(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x111:
		if busy {
			return 0
		}
		switch w & 0xffff {
		case 101:
			if s := chooseFile(); s != "" {
				textSet(sourceBox, s)
			}
		case 102:
			if s := chooseFolder("Choose the source folder"); s != "" {
				textSet(sourceBox, s)
			}
		case 103:
			if s := chooseFolder("Choose the output folder"); s != "" {
				textSet(outputBox, s)
			}
		case 104:
			run()
		case 105:
			textSet(outputBox, "")
		case 106:
			textSet(bytesBox, fmt.Sprint(defaultSkipBytes))
		}
		return 0
	case 0x233:
		if !busy {
			b := make([]uint16, 32768)
			shell.NewProc("DragQueryFileW").Call(w, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
			textSet(sourceBox, syscall.UTF16ToString(b))
		}
		shell.NewProc("DragFinish").Call(w)
		return 0
	case 0x10:
		if busy {
			return 0
		}
	case 2:
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := def.Call(h, uintptr(m), w, l)
	return r
}
func main() {
	runtime.LockOSThread()
	ole.NewProc("CoInitializeEx").Call(0, 2)
	defer ole.NewProc("CoUninitialize").Call()
	instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	font, _, _ = gdi.NewProc("GetStockObject").Call(17)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	name := wide("ByteTrimmer8390V3")
	wc := windowClass{Size: uint32(unsafe.Sizeof(windowClass{})), Proc: syscall.NewCallback(wnd), Instance: instance, Cursor: cursor, Background: 6, Name: name}
	rr, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if rr == 0 {
		msg("Could not register window.", 0x10)
		return
	}
	mainWin, _, _ = create.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide("Byte Trimmer 8390 - v3.0.0"))), 0x00CA0000, 0x80000000, 0x80000000, 710, 570, 0, 0, instance, 0)
	if mainWin == 0 {
		msg("Could not create window.", 0x10)
		return
	}
	label("Remove bytes from the beginning of each file. Originals are preserved.", 16, 14, 650)
	label("Source file or folder (or drag one here):", 16, 46, 650)
	sourceBox = edit("", 16, 68, 465, 201)
	button("File...", 490, 67, 88, 101)
	button("Folder...", 585, 67, 90, 102)
	label("Output extension (required)", 16, 108, 290)
	label("Only process input extension (optional)", 345, 108, 330)
	extBox = edit(loadExt(), 16, 130, 290, 202)
	filterBox = edit("", 345, 130, 330, 203)
	label("Bytes to remove from the beginning (default: 8390)", 16, 171, 650)
	bytesBox = edit(loadBytes(), 16, 193, 465, 207)
	button("Reset to 8390", 490, 192, 185, 106)
	label("Output folder (blank = trimmed subfolder beside source files)", 16, 231, 650)
	outputBox = edit("", 16, 253, 465, 204)
	button("Browse...", 490, 252, 88, 103)
	button("Default", 585, 252, 90, 105)
	recurseBox = child("BUTTON", "Include subfolders (preserve folder structure)", 0x10003, 0, 16, 295, 420, 24, 205)
	controls = append(controls, recurseBox)
	button("Start trimming", 490, 291, 185, 104)
	progressLabel = label("Ready.", 16, 333, 659)
	statusBox = child("EDIT", "Choose a file or folder, set the output extension and byte count, then click Start trimming.", 0x200000|0x800|0x4|0x40, 0x200, 16, 360, 659, 142, 206)
	if len(os.Args) > 1 {
		textSet(sourceBox, os.Args[1])
	}
	shell.NewProc("DragAcceptFiles").Call(mainWin, 1)
	user.NewProc("ShowWindow").Call(mainWin, 5)
	update.Call(mainWin)
	var m message
	for {
		r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		trans.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
