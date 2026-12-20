const deepestCause = 5;

export interface ErrorReportFacts {
  error: unknown;
  path: string;
  userAgent: string;
  at: Date;
  recentErrors: readonly string[];
}

export function errorMessage(error: unknown): string {
  if (error instanceof Error && error.message.trim() !== "") return error.message;
  if (typeof error === "string" && error.trim() !== "") return error;
  return "The app stopped with an unknown error.";
}

export function errorDetails(error: unknown): string {
  if (error instanceof Error) return error.stack ?? `${error.name}: ${error.message}`;
  if (typeof error === "string") return error;
  try {
    return JSON.stringify(error, null, 2) ?? String(error);
  } catch {
    return String(error);
  }
}

export function errorReport(facts: ErrorReportFacts): string {
  const lines = [
    `Page: ${facts.path}`,
    `Time: ${facts.at.toISOString()}`,
    `Browser: ${facts.userAgent}`,
    "",
    errorDetails(facts.error),
    ...causeLines(facts.error),
  ];
  if (facts.recentErrors.length > 0) {
    lines.push("", "Recent errors:", ...facts.recentErrors);
  }
  return lines.join("\n");
}

function causeLines(error: unknown): string[] {
  const lines: string[] = [];
  let cause = error instanceof Error ? error.cause : undefined;
  for (let depth = 0; cause !== undefined && depth < deepestCause; depth += 1) {
    lines.push("", "Caused by:", errorDetails(cause));
    cause = cause instanceof Error ? cause.cause : undefined;
  }
  return lines;
}
