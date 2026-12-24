import { useEffect, useState } from "react";

import { useAuthHeaders } from "@/pages/use-auth-headers";

export function usePageText(url: string, wanted: boolean) {
  const headers = useAuthHeaders();
  const authorization = headers.Authorization ?? "";
  const [text, setText] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    if (!wanted) return undefined;
    let current = true;
    fetch(url, { headers: { Authorization: authorization } })
      .then((response) => (response.ok ? response.text() : Promise.reject(new Error("missing"))))
      .then((body) => {
        if (current) setText(body);
      })
      .catch(() => {
        if (current) setFailed(true);
      });
    return () => {
      current = false;
    };
  }, [url, wanted, authorization]);

  return { text, failed };
}
