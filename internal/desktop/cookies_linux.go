//go:build desktop && linux

package desktop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego"
)

const sqliteCookieStorage = 1

var webKitLibraries = []string{"libwebkitgtk-6.0.so.4", "libwebkitgtk-6.0.so"}

var cookieFunctions = []string{
	"webkit_network_session_get_default",
	"webkit_network_session_get_cookie_manager",
	"webkit_cookie_manager_set_persistent_storage",
}

func keepCookies(home string) error {
	folder := filepath.Join(home, webviewFolder)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("make the webview folder: %w", err)
	}
	library, err := openWebKit()
	if err != nil {
		return err
	}
	for _, name := range cookieFunctions {
		if _, err := purego.Dlsym(library, name); err != nil {
			return fmt.Errorf("find %s in webkit: %w", name, err)
		}
	}
	var defaultSession func() uintptr
	var cookieManager func(session uintptr) uintptr
	var keepIn func(manager uintptr, path string, storage int32)
	purego.RegisterLibFunc(&defaultSession, library, cookieFunctions[0])
	purego.RegisterLibFunc(&cookieManager, library, cookieFunctions[1])
	purego.RegisterLibFunc(&keepIn, library, cookieFunctions[2])
	manager := cookieManager(defaultSession())
	if manager == 0 {
		return errors.New("webkit has no cookie manager")
	}
	keepIn(manager, filepath.Join(folder, "cookies.sqlite"), sqliteCookieStorage)
	return nil
}

func openWebKit() (uintptr, error) {
	var failures []error
	for _, name := range webKitLibraries {
		library, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return library, nil
		}
		failures = append(failures, err)
	}
	return 0, fmt.Errorf("open webkit: %w", errors.Join(failures...))
}
