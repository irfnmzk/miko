export interface TimestampFormatOptions {
  locale?: string;
  timeZone?: string;
}

function formatTimestamp(
  timestamp: string,
  dateStyle: "short" | "medium",
  options: TimestampFormatOptions = {},
): string {
  const moment = new Date(timestamp);
  if (timestamp === "" || Number.isNaN(moment.getTime())) return "";
  return new Intl.DateTimeFormat(options.locale, {
    dateStyle,
    timeStyle: "short",
    timeZone: options.timeZone,
  }).format(moment);
}

export function accountResetText(timestamp: string, options: TimestampFormatOptions = {}): string {
  const resetAt = formatTimestamp(timestamp, "medium", options);
  return resetAt ? `Resets ${resetAt}.` : "";
}

export function vaultTimestampText(
  timestamp: string,
  options: TimestampFormatOptions = {},
): string {
  return formatTimestamp(timestamp, "short", options);
}

export function workspaceBuiltText(
  timestamp: string,
  options: TimestampFormatOptions = {},
): string {
  return formatTimestamp(timestamp, "short", options);
}
