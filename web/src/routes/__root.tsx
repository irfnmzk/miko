import { Outlet, createRootRoute } from "@tanstack/react-router";

import { useNotificationLinks } from "~/features/notifications/use-notification-links";
import { AppLayout } from "~/features/sidebar/app-layout";

export const Route = createRootRoute({
  component: RootLayout,
});

function RootLayout() {
  useNotificationLinks();
  return (
    <AppLayout>
      <Outlet />
    </AppLayout>
  );
}
