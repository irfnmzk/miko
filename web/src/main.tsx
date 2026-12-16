import "@fontsource-variable/inter";
import "./index.css";

import { RouterProvider, createRouter } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { AuthGate } from "~/features/auth/auth-gate";
import { DesktopWindowFrame } from "~/features/desktop/desktop-window-frame";
import { followSystemTheme } from "~/lib/theme";
import { routeTree } from "~/routeTree.gen";
import { registerServiceWorker } from "~/service-worker/register-service-worker";

const router = createRouter({ routeTree });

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
      <AuthGate>
        <RouterProvider router={router} />
      </AuthGate>
      <DesktopWindowFrame />
    </StrictMode>,
  );
}

followSystemTheme();
mountApp();
registerServiceWorker();
