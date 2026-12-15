import { createFileRoute } from "@tanstack/react-router";

import { NewGroupView } from "~/features/groups/new-group-view";

export const Route = createFileRoute("/groups/new")({
  component: NewGroupView,
});
