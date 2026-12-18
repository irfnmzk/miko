//go:build windows

package computer

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var documentsFolderID = syscall.GUID{Data1: 0xFDD39AD0, Data2: 0x238F, Data3: 0x46AF, Data4: [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}

func PCBaseFolder() (string, error) {
	if documents, found := knownDocumentsFolder(); found {
		return documents, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents"), nil
}

func knownDocumentsFolder() (string, bool) {
	find := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
	free := syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")
	if find.Find() != nil || free.Find() != nil {
		return "", false
	}
	var found *uint16
	result, _, _ := find.Call(uintptr(unsafe.Pointer(&documentsFolderID)), 0, 0, uintptr(unsafe.Pointer(&found)))
	if found == nil {
		return "", false
	}
	defer free.Call(uintptr(unsafe.Pointer(found)))
	if result != 0 {
		return "", false
	}
	return wideString(found), true
}

func wideString(start *uint16) string {
	characters := []uint16{}
	for pointer := start; *pointer != 0; pointer = (*uint16)(unsafe.Add(unsafe.Pointer(pointer), 2)) {
		characters = append(characters, *pointer)
	}
	return syscall.UTF16ToString(characters)
}
