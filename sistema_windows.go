package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	shellDLL      = syscall.NewLazyDLL("shell32.dll")
	shellExecute  = shellDLL.NewProc("ShellExecuteW")
	getKnownPath  = shellDLL.NewProc("SHGetKnownFolderPath")
	freeCOMMemory = comDLL.NewProc("CoTaskMemFree")
	kernelDLL     = syscall.NewLazyDLL("kernel32.dll")
	wideStringLen = kernelDLL.NewProc("lstrlenW")
	diskFreeSpace = kernelDLL.NewProc("GetDiskFreeSpaceExW")
	volumeInfo    = kernelDLL.NewProc("GetVolumeInformationW")
	driveType     = kernelDLL.NewProc("GetDriveTypeW")
	logicalDrives = kernelDLL.NewProc("GetLogicalDrives")
	messageBox    = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

type volumeUsage struct {
	Capacity  uint64 `json:"capacity"`
	Used      uint64 `json:"used"`
	Available uint64 `json:"available"`
}

func systemVolume(home string) string {
	for _, path := range []string{os.Getenv("SystemRoot"), home} {
		if drive := filepath.VolumeName(path); len(drive) == 2 && isLocalDrive(drive+`\`) {
			return drive + `\`
		}
	}
	return ""
}

func localDrives() []string {
	mask, _, _ := logicalDrives.Call()
	drives := make([]string, 0)
	for letter := 0; letter < 26; letter++ {
		root := string(rune('A'+letter)) + `:\`
		if mask&(1<<letter) != 0 && isLocalDrive(root) {
			drives = append(drives, root)
		}
	}
	return drives
}

func isLocalDrive(root string) bool {
	wide, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return false
	}
	kind, _, _ := driveType.Call(uintptr(unsafe.Pointer(wide)))
	const removable, fixed = 2, 3
	return kind == fixed || kind == removable
}

func samePath(a, b string) bool {
	return strings.EqualFold(a, b)
}

func localDirectory(path string) bool {
	drive := filepath.VolumeName(path)
	if len(drive) != 2 || drive[1] != ':' || !filepath.IsAbs(path) ||
		strings.ContainsAny(path[2:], `:*?"<>|`) || !isLocalDrive(drive+`\`) {
		return false
	}
	for directory := filepath.Clean(path); ; directory = filepath.Dir(directory) {
		wide, err := syscall.UTF16PtrFromString(fileAPIBuffer(directory))
		if err != nil {
			return false
		}
		attributes, err := syscall.GetFileAttributes(wide)
		if err != nil || attributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 ||
			attributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return false
		}
		if len(directory) == 3 {
			return true
		}
	}
}

func fileAPIBuffer(path string) string {
	if len(path) >= 248 {
		return `\\?\` + path
	}
	return path
}

func readVolumeUsage(root string) *volumeUsage {
	if len(root) != 3 {
		return nil
	}
	wide, err := syscall.UTF16PtrFromString(root)
	if err != nil {
		return nil
	}
	var capacity, free, available uint64
	ok, _, _ := diskFreeSpace.Call(uintptr(unsafe.Pointer(wide)), uintptr(unsafe.Pointer(&available)), uintptr(unsafe.Pointer(&capacity)), uintptr(unsafe.Pointer(&free)))
	if ok == 0 || capacity < free || capacity == 0 {
		return nil
	}
	return &volumeUsage{Capacity: capacity, Used: capacity - free, Available: available}
}

func openTarget(target string) error {
	wide, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	result, _, _ := shellExecute.Call(0, 0, uintptr(unsafe.Pointer(wide)), 0, 0, 1)
	if result <= 32 {
		return errors.New("Windows shell could not open the target")
	}
	return nil
}

func volumeSerial(path string) uint32 {
	root, err := syscall.UTF16PtrFromString(filepath.VolumeName(path) + `\`)
	if err != nil {
		return 0
	}
	var serial uint32
	volumeInfo.Call(uintptr(unsafe.Pointer(root)), 0, 0, uintptr(unsafe.Pointer(&serial)), 0, 0, 0, 0)
	return serial
}

type folderLabel struct {
	Spanish string `json:"es"`
	English string `json:"en"`
}

type knownFolder struct {
	Path string `json:"path"`
	folderLabel
}

func windowsKnownFolders() []knownFolder {
	locations := []struct {
		id    syscall.GUID
		label folderLabel
	}{
		{syscall.GUID{0x374DE290, 0x123F, 0x4565, [8]byte{0x91, 0x64, 0x39, 0xC4, 0x92, 0x5E, 0x46, 0x7B}}, folderLabel{"Descargas", "Downloads"}},
		{syscall.GUID{0xFDD39AD0, 0x238F, 0x46AF, [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}, folderLabel{"Documentos", "Documents"}},
		{syscall.GUID{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}, folderLabel{"Escritorio", "Desktop"}},
		{syscall.GUID{0x33E28130, 0x4E1E, 0x4676, [8]byte{0x83, 0x5A, 0x98, 0x39, 0x5C, 0x3B, 0xC3, 0xBB}}, folderLabel{"Imágenes", "Pictures"}},
		{syscall.GUID{0x4BD8D571, 0x6D19, 0x48D3, [8]byte{0xBE, 0x97, 0x42, 0x22, 0x20, 0x08, 0x0E, 0x43}}, folderLabel{"Música", "Music"}},
		{syscall.GUID{0x18989B1D, 0x99B5, 0x455B, [8]byte{0x84, 0x1C, 0xAB, 0x7C, 0x74, 0xE4, 0xDD, 0xFC}}, folderLabel{"Vídeos", "Videos"}},
		{syscall.GUID{0x0762D272, 0xC50A, 0x4BB0, [8]byte{0xA3, 0x82, 0x69, 0x7D, 0xCD, 0x72, 0x9B, 0x80}}, folderLabel{"Usuarios", "Users"}},
		{syscall.GUID{0x905E63B6, 0xC1BF, 0x494E, [8]byte{0xB2, 0x9C, 0x65, 0xB7, 0x32, 0xD3, 0xD2, 0x1A}}, folderLabel{"Archivos de programa", "Program Files"}},
		{syscall.GUID{0x7C5A40EF, 0xA0FB, 0x4BFC, [8]byte{0x87, 0x4A, 0xC0, 0xF2, 0xE0, 0xB9, 0xFA, 0x8E}}, folderLabel{"Archivos de programa (x86)", "Program Files (x86)"}},
	}
	folders := make([]knownFolder, 0, len(locations))
	for _, location := range locations {
		if path := knownFolderPath(location.id); path != "" && localDirectory(path) {
			folders = append(folders, knownFolder{path, location.label})
		}
	}
	return folders
}

func knownFolderPath(id syscall.GUID) string {
	var raw *uint16
	const doNotVerify = 0x4000
	result, _, _ := getKnownPath.Call(uintptr(unsafe.Pointer(&id)), doNotVerify, 0, uintptr(unsafe.Pointer(&raw)))
	if raw == nil {
		return ""
	}
	defer freeCOMMemory.Call(uintptr(unsafe.Pointer(raw)))
	if result != 0 {
		return ""
	}
	size, _, _ := wideStringLen.Call(uintptr(unsafe.Pointer(raw)))
	return filepath.Clean(syscall.UTF16ToString(unsafe.Slice(raw, size)))
}

func showStartupError(err error) {
	title, _ := syscall.UTF16PtrFromString("File Storage")
	body, _ := syscall.UTF16PtrFromString(err.Error())
	messageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10)
}
