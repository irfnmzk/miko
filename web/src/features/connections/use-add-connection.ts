import { type FormEvent, useState } from "react";

import { addConnection, checkServer, describeError } from "~/api/client";
import type { ServerCheck } from "~/api/types";
import { ConnectionAuthOAuth } from "~/api/types";
import { useSignIn } from "~/features/connections/use-sign-in";
import { showConnection } from "~/state/settings-store";

export function useAddConnection() {
  const [url, setUrlValue] = useState("");
  const [check, setCheck] = useState<ServerCheck | null>(null);
  const [checking, setChecking] = useState(false);
  const [checkError, setCheckError] = useState<string | null>(null);
  const signIn = useSignIn();

  function setUrl(value: string) {
    setUrlValue(value);
    setCheck(null);
    setCheckError(null);
  }

  async function checkUrl(value: string) {
    setChecking(true);
    setCheckError(null);
    try {
      setCheck(await checkServer(value.trim()));
    } catch (error) {
      setCheck(null);
      setCheckError(describeError(error, "Could not check that server."));
    } finally {
      setChecking(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (url.trim() !== "") void checkUrl(url);
  }

  function tryInstead(value: string) {
    setUrlValue(value);
    void checkUrl(value);
  }

  async function connect() {
    if (check === null) return;
    const opensTab = check.authKind === ConnectionAuthOAuth;
    const connection = await signIn.run(() => addConnection(check.url), opensTab);
    if (connection !== null) showConnection(connection.id);
  }

  return {
    url,
    setUrl,
    check,
    checking,
    error: checkError ?? signIn.error,
    signingIn: signIn.busy,
    waiting: signIn.phase === "waiting",
    submit,
    tryInstead,
    connect: () => void connect(),
  };
}
