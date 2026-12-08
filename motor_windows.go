package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unicode/utf16"
)

const engineSHA256 = "c6925752fe688aa72115723f23dbb95a7e1c55f094a7d7f30acb5f509a38045b"

var (
	errTarget          = errors.New("the scan target is not an accessible local directory")
	errEngineIntegrity = errors.New("WinDirStat executable does not match the pinned release")
	errEngineMissing   = errors.New("the bundled WinDirStat executable is missing")
	errEngineBlocked   = errors.New("Windows application control blocked the WinDirStat executable")
)

func runEngine(ctx context.Context, engine, root string, duplicateScan bool, consume func(string) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !localDirectory(root) {
		return errTarget
	}
	binaryData, err := os.ReadFile(engine)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errEngineMissing
		}
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(binaryData)) != engineSHA256 {
		return errEngineIntegrity
	}
	directory, err := os.MkdirTemp("", "FileStorage-")
	if err != nil {
		return err
	}
	// The engine's configuration and report live in an app-owned temporary directory.
	defer os.RemoveAll(directory)
	program := filepath.Join(directory, "WinDirStat.exe")
	if err := os.WriteFile(program, binaryData, 0700); err != nil {
		return err
	}
	if err := writeEngineSettings(directory); err != nil {
		return err
	}
	mode := "/SaveTo"
	if duplicateScan {
		mode = "/SaveDupesTo"
	}
	report := filepath.Join(directory, "informe.csv")
	cmd := exec.CommandContext(ctx, program, mode, report, root)
	cmd.Dir = directory
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Run(); err != nil {
		if errors.Is(err, syscall.Errno(4551)) || errors.Is(err, syscall.Errno(1260)) {
			return fmt.Errorf("%w: %v", errEngineBlocked, err)
		}
		return fmt.Errorf("WinDirStat %s: %w", mode, err)
	}
	return consume(report)
}

func writeEngineSettings(directory string) error {
	// WinDirStat uses the INI beside its executable instead of its registry profile.
	// 9 is LANG_ENGLISH with SUBLANG_NEUTRAL in the bundled 2.9.3 resources.
	const settings = "[Options]\r\n" +
		"LanguageId=9\r\nAutoElevate=0\r\nShowElevationPrompt=0\r\nUseBackupRestore=0\r\n" +
		"ExcludeJunctions=1\r\nExcludeVolumeMountPoints=1\r\nExcludeSymbolicLinksDirectory=1\r\n" +
		"ExcludeSymbolicLinksFile=1\r\nFollowVolumeMountPoints=0\r\n" +
		"SkipDupeDetectionCloudLinks=1\r\nShowDupeDetectionCloudLinksWarning=0\r\nSampleLargeFiles=0\r\n" +
		"ShowFreeSpace=0\r\nShowUnknown=0\r\n" +
		"[DriveSelect]\r\nFilteringExcludeDirs="
	utf16Text := utf16.Encode([]rune(settings + directory + "\r\n"))
	output := make([]byte, 2+len(utf16Text)*2)
	binary.LittleEndian.PutUint16(output, 0xfeff)
	for index, unit := range utf16Text {
		binary.LittleEndian.PutUint16(output[2+index*2:], unit)
	}
	return os.WriteFile(filepath.Join(directory, "WinDirStat.ini"), output, 0600)
}
