import { useEffect, useState } from "react";

const copiedFor = 1500;

export function useCopied() {
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!copied) return undefined;
    const timer = window.setTimeout(() => setCopied(false), copiedFor);
    return () => window.clearTimeout(timer);
  }, [copied]);

  function run(text: string) {
    void navigator.clipboard.writeText(text).then(() => setCopied(true));
  }

  return { copied, run };
}
