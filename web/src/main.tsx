import "@fontsource-variable/inter";
import "./index.css";

import { RouterProvider, createRouter } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { AuthGate } from "~/features/auth/auth-gate";
import { CrashBoundary } from "~/features/crash/crash-boundary";
import { CrashScreen } from "~/features/crash/crash-screen";
import { recordPageErrors } from "~/features/crash/recent-errors-store";
import { DesktopWindowFrame } from "~/features/desktop/desktop-window-frame";
import { followAppearance } from "~/lib/theme";
import { routeTree } from "~/routeTree.gen";
import { registerServiceWorker } from "~/service-worker/register-service-worker";

const router = createRouter({
  routeTree,
  defaultErrorComponent: ({ error }) => <CrashScreen error={error} />,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

function mountApp() {
  const rootElement = document.getElementById("root");
  if (rootElement === null) throw new Error("Missing #root element.");
  createRoot(rootElement).render(
    <StrictMode>
      <CrashBoundary>
        <AuthGate>
          <RouterProvider router={router} />
        </AuthGate>
        <DesktopWindowFrame />
      </CrashBoundary>
    </StrictMode>,
  );
}

recordPageErrors(window);
followAppearance();
mountApp();
registerServiceWorker();
