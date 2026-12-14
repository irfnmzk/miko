import { createFileRoute } from "@tanstack/react-router";

import { DraftView } from "~/features/drafts/draft-view";

export const Route = createFileRoute("/build/new/$draftId")({
  component: DraftRoute,
});

function DraftRoute() {
  const { draftId } = Route.useParams();
  return <DraftView key={draftId} draftId={draftId} />;
}
