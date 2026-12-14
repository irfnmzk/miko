import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/sessions/$sessionId")({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: "/build/$sessionId",
      params: { sessionId: params.sessionId },
      replace: true,
    });
  },
});
