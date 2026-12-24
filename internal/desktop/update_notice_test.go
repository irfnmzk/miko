//go:build desktop

package desktop

import "testing"

func TestAnUpdateNoticeIsShownOncePerVersion(t *testing.T) {
	notices := &updateNotices{file: &savedFile{home: t.TempDir()}}
	update := availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp}
	shown := 0

	notices.offer(update, func() { shown++ })
	notices.dismiss(update.Version)
	notices = &updateNotices{file: notices.file}
	notices.offer(update, func() { shown++ })
	notices.offer(availableUpdate{Version: "v1.5.0", UpdatedBy: updatedByApp}, func() { shown++ })

	if shown != 2 {
		t.Fatalf("shown %d times, want once for each version", shown)
	}
}

func TestAnUpdateNoticeWaitsForTheCurrentDialog(t *testing.T) {
	notices := &updateNotices{file: &savedFile{home: t.TempDir()}}
	shown := 0
	update := availableUpdate{Version: "v1.4.0", UpdatedBy: updatedByApp}

	notices.offer(update, func() { shown++ })
	notices.offer(update, func() { shown++ })
	notices.done()
	notices.offer(update, func() { shown++ })

	if shown != 2 {
		t.Fatalf("shown %d times, want one current and one later dialog", shown)
	}
}

func TestOnlyAppManagedUpdatesShowANativeNotice(t *testing.T) {
	notices := &updateNotices{file: &savedFile{home: t.TempDir()}}
	shown := 0

	notices.offer(availableUpdate{Version: "v1.4.0", UpdatedBy: updatedBySystem}, func() { shown++ })
	notices.offer(availableUpdate{Version: "v1.4.0"}, func() { shown++ })

	if shown != 0 {
		t.Fatalf("shown %d times, want no native notice", shown)
	}
}
