import type { PushNotice } from "~/api/types";
import { isDesktopWindow, sendTargetedWindowAction } from "~/features/desktop/desktop-bridge";

export function desktopNoticeTarget(notice: PushNotice): string {
  return JSON.stringify({
    title: notice.title,
    body: notice.body,
    url: notice.url,
    tag: notice.tag,
  });
}

export function showDesktopNotice(notice: PushNotice): void {
  if (!isDesktopWindow() || document.hasFocus()) return;
  sendTargetedWindowAction("notify", desktopNoticeTarget(notice));
}
