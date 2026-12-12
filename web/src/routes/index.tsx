import { createFileRoute } from "@tanstack/react-router";

import { NoActiveSessionState } from "~/features/sidebar/no-active-session-state";

export const Route = createFileRoute("/")({
  component: NoActiveSessionState,
});
