package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var releaseVersion = "dev"

const shortcutIconName = "File Storage.ico"

var (
	desktopFolderID = syscall.GUID{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}
	linkClass       = syscall.GUID{0x00021401, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	shellLinkID     = syscall.GUID{0x000214F9, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	persistFileID   = syscall.GUID{0x0000010B, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	notifyShell     = shellDLL.NewProc("SHChangeNotify")
)

func (a *application) installShortcut(w http.ResponseWriter, _ *http.Request) {
	if !a.installLock.TryLock() {
		http.Error(w, "Installation in progress", http.StatusConflict)
		return
	}
	defer a.installLock.Unlock()
	local, err := os.UserCacheDir()
	desktop := knownFolderPath(desktopFolderID)
	executable, exeErr := os.Executable()
	if releaseVersion == "dev" || err != nil || exeErr != nil || desktop == "" {
		http.Error(w, "Use the extracted Windows package to install a shortcut", http.StatusBadRequest)
		return
	}
	target, err := installPortableCopy(filepath.Join(local, "Programs", "File Storage"), executable, a.engine)
	if err == nil {
		err = createDesktopLink(desktop, target)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		http.Error(w, "Could not install the desktop shortcut", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func installPortableCopy(programs, executable, engine string) (string, error) {
	app, err := os.ReadFile(executable)
	if err != nil {
		return "", err
	}
	binary, err := os.ReadFile(engine)
	if err != nil {
		return "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(binary)) != engineSHA256 {
		return "", errEngineIntegrity
	}
	checksum := sha256.Sum256(app)
	destination := filepath.Join(programs, fmt.Sprintf("%s-%x", releaseVersion, checksum[:4]))
	target := filepath.Join(destination, "File Storage.exe")
	if original, err := os.ReadFile(target); err == nil && sha256.Sum256(original) == checksum {
		return target, nil
	}
	if err := os.MkdirAll(programs, 0700); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(programs, ".instalando-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	for name, payload := range map[string][]byte{
		"File Storage.exe": app, filepath.Join("motor", "WinDirStat.exe"): binary,
	} {
		path := filepath.Join(staging, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return "", err
		}
		if err := os.WriteFile(path, payload, 0700); err != nil {
			return "", err
		}
	}
	icon, err := assets.ReadFile("web/file-storage.ico")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(staging, shortcutIconName), icon, 0600); err != nil {
		return "", err
	}
	licenses := filepath.Join(filepath.Dir(executable), "licencias")
	if err := os.CopyFS(filepath.Join(staging, "licencias"), os.DirFS(licenses)); err != nil {
		return "", err
	}
	if err := os.Rename(staging, destination); err != nil {
		// Another instance may have finished installing the same build.
		if other, readErr := os.ReadFile(target); readErr != nil || sha256.Sum256(other) != checksum {
			return "", err
		}
	}
	return target, nil
}

func createDesktopLink(desktop, target string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := initializeCOM.Call(0, 2); int32(hr) < 0 {
		return errors.New("could not initialize the Windows shell")
	}
	defer uninitializeCOM.Call()
	var link *struct{ methods *[21]uintptr }
	hr, _, _ := createCOMObject.Call(uintptr(unsafe.Pointer(&linkClass)), 0, 1,
		uintptr(unsafe.Pointer(&shellLinkID)), uintptr(unsafe.Pointer(&link)))
	if int32(hr) < 0 || link == nil {
		return errors.New("could not create a Windows shortcut")
	}
	linkHandle := uintptr(unsafe.Pointer(link))
	defer syscall.SyscallN(link.methods[2], linkHandle)

	var file *struct{ methods *[9]uintptr }
	hr, _, _ = syscall.SyscallN(link.methods[0], linkHandle, uintptr(unsafe.Pointer(&persistFileID)), uintptr(unsafe.Pointer(&file)))
	if int32(hr) < 0 || file == nil {
		return errors.New("could not open the shortcut writer")
	}
	fileHandle := uintptr(unsafe.Pointer(file))
	defer syscall.SyscallN(file.methods[2], fileHandle)
	name := filepath.Join(desktop, "File Storage.lnk")
	if _, err := os.Stat(name); err == nil {
		previous := make([]uint16, 32768)
		wide, _ := syscall.UTF16PtrFromString(name)
		loaded, _, _ := syscall.SyscallN(file.methods[5], fileHandle, uintptr(unsafe.Pointer(wide)), 0)
		read, _, _ := syscall.SyscallN(link.methods[3], linkHandle, uintptr(unsafe.Pointer(&previous[0])), uintptr(len(previous)), 0, 4)
		existing := syscall.UTF16ToString(previous)
		managedDir := filepath.Dir(filepath.Dir(target)) + string(filepath.Separator)
		if int32(loaded) < 0 || int32(read) < 0 || !strings.HasPrefix(strings.ToLower(existing), strings.ToLower(managedDir)) {
			name = filepath.Join(desktop, "File Storage (Kyndora).lnk")
			if _, err := os.Stat(name); err == nil {
				return errors.New("the desktop shortcut name is already in use")
			}
		}
	}
	// IShellLinkW methods for target, working directory, description and icon.
	for _, field := range []struct {
		index int
		text  string
	}{
		{20, target}, {9, filepath.Dir(target)}, {7, "File Storage · KyndoraSoftware"},
		{17, filepath.Join(filepath.Dir(target), shortcutIconName)}, {11, ""},
	} {
		wide, err := syscall.UTF16PtrFromString(field.text)
		if err != nil {
			return err
		}
		result, _, _ := syscall.SyscallN(link.methods[field.index], linkHandle, uintptr(unsafe.Pointer(wide)), 0)
		if int32(result) < 0 {
			return fmt.Errorf("could not set shortcut property %d", field.index)
		}
	}
	wide, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	hr, _, _ = syscall.SyscallN(file.methods[6], fileHandle, uintptr(unsafe.Pointer(wide)), 1) // IPersistFile::Save
	if int32(hr) < 0 {
		return errors.New("could not write the shortcut on the desktop")
	}
	notifyShell.Call(0x00002000, 0x0005, uintptr(unsafe.Pointer(wide)), 0) // SHCNE_UPDATEITEM, SHCNF_PATHW
	return nil
}
