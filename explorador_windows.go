package main

import (
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	comDLL              = syscall.NewLazyDLL("ole32.dll")
	initializeCOM       = comDLL.NewProc("CoInitializeEx")
	uninitializeCOM     = comDLL.NewProc("CoUninitialize")
	createCOMObject     = comDLL.NewProc("CoCreateInstance")
	allowForegroundCOM  = comDLL.NewProc("CoAllowSetForegroundWindow")
	automationDLL       = syscall.NewLazyDLL("oleaut32.dll")
	allocateBSTR        = automationDLL.NewProc("SysAllocString")
	freeBSTR            = automationDLL.NewProc("SysFreeString")
	windowDLL           = syscall.NewLazyDLL("user32.dll")
	setForegroundWindow = windowDLL.NewProc("SetForegroundWindow")
	setExplorerPosition = windowDLL.NewProc("SetWindowPos")
	isIconic            = windowDLL.NewProc("IsIconic")
	showWindowAsync     = windowDLL.NewProc("ShowWindowAsync")
	getAncestor         = windowDLL.NewProc("GetAncestor")
	isWindowVisible     = windowDLL.NewProc("IsWindowVisible")
	sysStringLen        = automationDLL.NewProc("SysStringLen")
)

var (
	shellBrowserClass   = syscall.GUID{Data1: 0xc08afd90, Data2: 0xf2a1, Data3: 0x11d1, Data4: [8]byte{0x84, 0x55, 0x00, 0xa0, 0xc9, 0x1f, 0x38, 0x80}}
	webBrowserInterface = syscall.GUID{Data1: 0xd30c1661, Data2: 0xcdaf, Data3: 0x11d0, Data4: [8]byte{0x8a, 0x3e, 0x00, 0xc0, 0x4f, 0xc9, 0xe2, 0x6e}}
	shellWindowsClass   = syscall.GUID{Data1: 0x9ba05972, Data2: 0xf6a8, Data3: 0x11cf, Data4: [8]byte{0xa4, 0x42, 0x00, 0xa0, 0xc9, 0x0a, 0x8f, 0x39}}
	shellWindowsID      = syscall.GUID{Data1: 0x85cb6900, Data2: 0x4d95, Data3: 0x11cf, Data4: [8]byte{0x96, 0x0c, 0x00, 0x80, 0xc7, 0xf4, 0xee, 0x85}}
)

// The vtable indices are the ABI of the inherited IWebBrowser2 interface.
const (
	browserRelease    = 2
	browserLocation   = 30
	browserWindow     = 37
	browserSetVisible = 41
	browserNavigate   = 52
)

type explorerBrowser struct{ methods *[53]uintptr }

type explorerVariant struct {
	kind     uint16
	reserved [3]uint16
	value    uintptr
	second   uintptr
}

func openFolder(path string) (bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := initializeCOM.Call(0, 2); int32(hr) < 0 {
		return false, openTarget(path)
	}
	defer uninitializeCOM.Call()

	opened, hwnd := showExplorerFolder(path)
	if !opened {
		if err := openTarget(path); err != nil {
			return false, err
		}
	}
	if hwnd == 0 {
		for attempt := 0; attempt < 12 && hwnd == 0; attempt++ {
			hwnd = explorerWindowAt(path)
			if hwnd == 0 {
				time.Sleep(80 * time.Millisecond)
			}
		}
	}
	return raiseExplorer(hwnd), nil
}

func showExplorerFolder(path string) (opened bool, hwnd uintptr) {
	wide, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false, 0
	}

	var browser *explorerBrowser
	hr, _, _ := createCOMObject.Call(
		uintptr(unsafe.Pointer(&shellBrowserClass)), 0, 4,
		uintptr(unsafe.Pointer(&webBrowserInterface)), uintptr(unsafe.Pointer(&browser)),
	)
	if int32(hr) < 0 || browser == nil {
		return false, 0
	}
	handle := uintptr(unsafe.Pointer(browser))
	defer syscall.SyscallN(browser.methods[browserRelease], handle)
	allowForegroundCOM.Call(handle, 0)

	bstr, _, _ := allocateBSTR.Call(uintptr(unsafe.Pointer(wide)))
	if bstr == 0 {
		return false, 0
	}
	defer freeBSTR.Call(bstr)
	target := explorerVariant{kind: 8, value: bstr} // VT_BSTR
	hr, _, _ = syscall.SyscallN(browser.methods[browserNavigate], handle, uintptr(unsafe.Pointer(&target)), 0, 0, 0, 0)
	if int32(hr) < 0 {
		return false, 0
	}
	hr, _, _ = syscall.SyscallN(browser.methods[browserSetVisible], handle, 0xffff)
	if int32(hr) < 0 {
		return false, 0
	}
	return true, explorerHandle(browser)
}

func explorerHandle(browser *explorerBrowser) uintptr {
	var hwnd uintptr
	hr, _, _ := syscall.SyscallN(browser.methods[browserWindow], uintptr(unsafe.Pointer(browser)), uintptr(unsafe.Pointer(&hwnd)))
	if int32(hr) < 0 || hwnd == 0 {
		return 0
	}
	root, _, _ := getAncestor.Call(hwnd, 2) // GA_ROOT
	return root
}

func explorerWindowAt(path string) uintptr {
	var windows *struct{ methods *[9]uintptr }
	hr, _, _ := createCOMObject.Call(uintptr(unsafe.Pointer(&shellWindowsClass)), 0, 5,
		uintptr(unsafe.Pointer(&shellWindowsID)), uintptr(unsafe.Pointer(&windows)))
	if int32(hr) < 0 || windows == nil {
		return 0
	}
	handle := uintptr(unsafe.Pointer(windows))
	defer syscall.SyscallN(windows.methods[2], handle)
	var count int32
	hr, _, _ = syscall.SyscallN(windows.methods[7], handle, uintptr(unsafe.Pointer(&count)))
	if int32(hr) < 0 {
		return 0
	}
	for index := count - 1; index >= 0; index-- {
		position := explorerVariant{kind: 3, value: uintptr(index)} // VT_I4
		var item *struct{ methods *[3]uintptr }
		hr, _, _ = syscall.SyscallN(windows.methods[8], handle, uintptr(unsafe.Pointer(&position)), uintptr(unsafe.Pointer(&item)))
		if int32(hr) < 0 || item == nil {
			continue
		}
		var browser *explorerBrowser
		itemHandle := uintptr(unsafe.Pointer(item))
		hr, _, _ = syscall.SyscallN(item.methods[0], itemHandle, uintptr(unsafe.Pointer(&webBrowserInterface)), uintptr(unsafe.Pointer(&browser)))
		syscall.SyscallN(item.methods[2], itemHandle)
		if int32(hr) < 0 || browser == nil {
			continue
		}
		browserHandle := uintptr(unsafe.Pointer(browser))
		var location *uint16
		hr, _, _ = syscall.SyscallN(browser.methods[browserLocation], browserHandle, uintptr(unsafe.Pointer(&location)))
		var hwnd uintptr
		if int32(hr) >= 0 && location != nil {
			length, _, _ := sysStringLen.Call(uintptr(unsafe.Pointer(location)))
			address := syscall.UTF16ToString(unsafe.Slice(location, length))
			if uri, err := url.Parse(address); err == nil && uri.Scheme == "file" && uri.Host == "" &&
				samePath(path, filepath.Clean(filepath.FromSlash(strings.TrimPrefix(uri.Path, "/")))) {
				hwnd = explorerHandle(browser)
			}
		}
		if location != nil {
			freeBSTR.Call(uintptr(unsafe.Pointer(location)))
		}
		syscall.SyscallN(browser.methods[2], browserHandle)
		if hwnd != 0 {
			return hwnd
		}
	}
	return 0
}

func raiseExplorer(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	if minimized, _, _ := isIconic.Call(hwnd); minimized != 0 {
		showWindowAsync.Call(hwnd, 9) // SW_RESTORE
	}
	for attempt := 0; attempt < 8; attempt++ {
		if visible, _, _ := isWindowVisible.Call(hwnd); visible != 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if result, _, _ := setForegroundWindow.Call(hwnd); result != 0 {
		return true
	}
	// Raise the Explorer window even when Windows leaves keyboard focus with the browser.
	const showWithoutMovingOrActivating = 0x0001 | 0x0002 | 0x0010 | 0x0040
	topmost, notTopmost := ^uintptr(0), ^uintptr(1)
	raised, _, _ := setExplorerPosition.Call(hwnd, topmost, 0, 0, 0, 0, showWithoutMovingOrActivating)
	if raised != 0 {
		time.Sleep(150 * time.Millisecond)
		setExplorerPosition.Call(hwnd, notTopmost, 0, 0, 0, 0, showWithoutMovingOrActivating)
	}
	return raised != 0
}
