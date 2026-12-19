import { useEffect, useState } from "react";

import { errorMessage, errorReport } from "~/features/crash/error-report";
import { useRecentErrorsStore } from "~/features/crash/recent-errors-store";

export type CopyState = "idle" | "copied" | "failed";

export function useCrashScreen(error: unknown) {
  const recentErrors = useRecentErrorsStore((store) => store.errors);
  const [at] = useState(() => new Date());
  const [copyState, setCopyState] = useState<CopyState>("idle");

  useEffect(() => {
    if (copyState === "idle") return undefined;
    const timer = window.setTimeout(() => setCopyState("idle"), 2000);
    return () => window.clearTimeout(timer);
  }, [copyState]);

  const report = errorReport({
    error,
    path: window.location.pathname,
    userAgent: navigator.userAgent,
    at,
    recentErrors,
  });

  const copy = () => {
    if (navigator.clipboard === undefined) {
      setCopyState("failed");
      return;
    }
    navigator.clipboard.writeText(report).then(
      () => setCopyState("copied"),
      () => setCopyState("failed"),
    );
  };

  return {
    message: errorMessage(error),
    report,
    copyState,
    copy,
    reload: () => window.location.reload(),
    goHome: () => window.location.assign("/"),
  };
}
