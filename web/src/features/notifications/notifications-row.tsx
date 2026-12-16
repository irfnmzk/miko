import { BellIcon, BellOffIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { statusText } from "~/features/notifications/push-support";
import { usePushNotifications } from "~/features/notifications/use-push-notifications";

export function NotificationsRow() {
  const notifications = usePushNotifications();
  const { support, subscribed, busy } = notifications;
  const Icon = subscribed ? BellIcon : BellOffIcon;

  return (
    <li className="flex min-w-0 flex-col gap-3 px-4 py-3">
      <div className="flex min-w-0 items-center gap-3">
        <Icon aria-hidden className="size-5 shrink-0 text-muted-foreground" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium text-foreground">
            Notifications on this device
          </span>
          <span className="text-xs text-muted-foreground">{statusText(support, subscribed)}</span>
        </span>
        {support === "ready" && subscribed === false ? (
          <Button
            size="sm"
            variant="outline"
            disabled={busy}
            onClick={() => void notifications.turnOn()}
          >
            Turn on
          </Button>
        ) : null}
        {support === "ready" && subscribed ? (
          <div className="flex shrink-0 gap-2">
            <Button
              size="sm"
              variant="outline"
              disabled={busy}
              onClick={() => void notifications.sendTest()}
            >
              Send a test
            </Button>
            <Button
              size="sm"
              variant="ghost"
              disabled={busy}
              onClick={() => void notifications.turnOff()}
            >
              Turn off
            </Button>
          </div>
        ) : null}
      </div>
      {notifications.message ? (
        <p className="text-xs text-muted-foreground">{notifications.message}</p>
      ) : null}
      {notifications.error ? (
        <p role="alert" className="text-xs text-destructive-foreground">
          {notifications.error}
        </p>
      ) : null}
    </li>
  );
}
