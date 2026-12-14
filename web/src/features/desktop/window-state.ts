export function readMaximised(detail: unknown): boolean {
  if (typeof detail !== "object" || detail === null || !("maximised" in detail)) return false;
  return detail.maximised === true;
}
