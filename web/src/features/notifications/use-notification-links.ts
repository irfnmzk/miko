import { useRouter } from "@tanstack/react-router";
import { useEffect } from "react";

import { openPathEvent } from "~/features/desktop/desktop-bridge";
import {
  pathFromDesktopEvent,
  pathFromWorkerMessage,
} from "~/features/notifications/notification-link";

export function useNotificationLinks(): void {
  const router = useRouter();

  useEffect(() => {
    const open = (path: string | null) => {
      if (path !== null) router.history.push(path);
    };
    const onWorkerMessage = (message: MessageEvent) => open(pathFromWorkerMessage(message.data));
    const onDesktopOpen = (event: Event) => {
      if (event instanceof CustomEvent) open(pathFromDesktopEvent(event.detail));
    };
    const workers = "serviceWorker" in navigator ? navigator.serviceWorker : null;
    workers?.addEventListener("message", onWorkerMessage);
    workers?.startMessages();
    window.addEventListener(openPathEvent, onDesktopOpen);
    return () => {
      workers?.removeEventListener("message", onWorkerMessage);
      window.removeEventListener(openPathEvent, onDesktopOpen);
    };
  }, [router]);
}
