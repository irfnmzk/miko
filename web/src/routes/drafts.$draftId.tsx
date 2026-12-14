import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/drafts/$draftId")({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: "/build/new/$draftId",
      params: { draftId: params.draftId },
      replace: true,
    });
  },
});
