import { useEffect, useState } from "react";

import {
  connectionDetails,
  describeError,
  reconnectConnection,
  removeConnection,
  setConnectionGrant,
  setToolRule,
} from "~/api/client";
import type { ConnectionDetails, ToolRule } from "~/api/types";
import { ConnectionAuthOAuth } from "~/api/types";
import { useSignIn } from "~/features/connections/use-sign-in";
import { useConnectionsStore } from "~/state/connections-store";
import { showConnection } from "~/state/settings-store";

export function useConnectionDetails(connectionId: string) {
  const [details, setDetails] = useState<ConnectionDetails | null>(null);
  const [error, setError] = useState<string | null>(null);
  const signIn = useSignIn();

  useEffect(() => {
    let current = true;
    function load() {
      connectionDetails(connectionId)
        .then((loaded) => {
          if (current) setDetails(loaded);
        })
        .catch((caught: unknown) => {
          if (current) setError(describeError(caught, "Could not load the connection."));
        });
    }
    load();
    const stopListening = useConnectionsStore.subscribe(load);
    return () => {
      current = false;
      stopListening();
    };
  }, [connectionId]);

  async function attempt(action: () => Promise<void>) {
    setError(null);
    try {
      await action();
    } catch (caught) {
      setError(describeError(caught, "That did not work."));
    }
  }

  function changeRule(tool: string, rule: ToolRule) {
    void attempt(() => setToolRule(connectionId, tool, rule));
  }

  function changeGrant(botId: string, granted: boolean) {
    void attempt(() => setConnectionGrant(connectionId, botId, granted));
  }

  function remove() {
    void attempt(async () => {
      await removeConnection(connectionId);
      showConnection(null);
    });
  }

  function reconnect() {
    const opensTab = details?.connection.authKind === ConnectionAuthOAuth;
    void signIn.run(() => reconnectConnection(connectionId), opensTab);
  }

  return {
    details,
    error: error ?? signIn.error,
    reconnecting: signIn.busy,
    changeRule,
    changeGrant,
    remove,
    reconnect,
  };
}
