import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { createSession } from "~/api/client";
import { upsertSession } from "~/state/sessions-store";

export function useCreateSession() {
  const navigate = useNavigate();
  const [creating, setCreating] = useState(false);

  async function createNewSession() {
    if (creating) return;
    setCreating(true);
    try {
      const session = await createSession();
      upsertSession(session);
      await navigate({ to: "/sessions/$sessionId", params: { sessionId: session.id } });
    } catch (error) {
      console.error("Could not create a session.", error);
    } finally {
      setCreating(false);
    }
  }

  return { createNewSession, creating };
}
