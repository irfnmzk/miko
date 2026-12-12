import "@fontsource-variable/inter";
import "./index.css";

import { RouterProvider, createRouter } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { followSystemTheme } from "~/lib/theme";
import { routeTree } from "~/routeTree.gen";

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
      <RouterProvider router={router} />
    </StrictMode>,
  );
}

followSystemTheme();
mountApp();
