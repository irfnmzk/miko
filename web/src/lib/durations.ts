const secondMs = 1_000;

export function elapsedMs(startIso: string, endMs: number): number {
  const startMs = Date.parse(startIso);
  if (Number.isNaN(startMs)) return 0;
  return Math.max(0, endMs - startMs);
}

export function formatWorkingDurationLabel(elapsed: number): string {
  const seconds = Number.isFinite(elapsed) ? Math.max(0, Math.floor(elapsed / secondMs)) : 0;
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m`;
  return `${Math.floor(minutes / 60)}h ${minutes % 60}m`;
}

export function formatWorkingTimer(elapsed: number): string {
  const seconds = Math.max(0, Math.floor(elapsed / secondMs));
  if (seconds < 60) return `${seconds}s`;
  return formatDuration(seconds * secondMs);
}

function formatLongDuration(totalSeconds: number): string {
  const hours = Math.floor(totalSeconds / 3_600);
  const minutes = Math.floor((totalSeconds % 3_600) / 60);
  const seconds = totalSeconds % 60;
  if (hours === 0) return `${minutes}m ${seconds}s`;
  if (minutes > 0) return `${hours}h ${minutes}m ${seconds}s`;
  return seconds > 0 ? `${hours}h ${seconds}s` : `${hours}h`;
}

export function formatDuration(durationMs: number): string {
  if (!Number.isFinite(durationMs) || durationMs < 0) return "0ms";
  if (durationMs < secondMs) return `${Math.max(1, Math.round(durationMs))}ms`;
  if (durationMs < 10 * secondMs) return `${Math.round(durationMs / 100) / 10}s`;
  const totalSeconds = Math.round(durationMs / secondMs);
  if (totalSeconds < 60) return `${totalSeconds}s`;
  return formatLongDuration(totalSeconds);
}
