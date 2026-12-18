//go:build desktop && !linux

package desktop

func keepCookies(home string) error {
	return nil
}
