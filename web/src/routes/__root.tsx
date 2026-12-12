import { Outlet, createRootRoute } from "@tanstack/react-router";

import { AppLayout } from "~/features/sidebar/app-layout";

export const Route = createRootRoute({
  component: RootLayout,
});

function RootLayout() {
  return (
    <AppLayout>
      <Outlet />
    </AppLayout>
  );
}
