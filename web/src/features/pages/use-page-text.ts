import { useEffect, useState } from "react";

type PageText = { url: string; text: string | null; failed: boolean };

export function usePageText(
  url: string,
  enabled: boolean,
): { text: string | null; failed: boolean } {
  const [state, setState] = useState<PageText | null>(null);

  useEffect(() => {
    if (!enabled) return undefined;
    const controller = new AbortController();
    fetch(url, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error(response.statusText);
        setState({ url, text: await response.text(), failed: false });
      })
      .catch(() => {
        if (!controller.signal.aborted) setState({ url, text: null, failed: true });
      });
    return () => controller.abort();
  }, [url, enabled]);

  if (state?.url !== url) return { text: null, failed: false };
  return { text: state.text, failed: state.failed };
}
