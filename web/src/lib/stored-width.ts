export function readStoredWidth(storage: Storage, key: string): number | null {
  const value = Number(storage.getItem(key) ?? Number.NaN);
  return Number.isFinite(value) && value > 0 ? value : null;
}

export function writeStoredWidth(storage: Storage, key: string, width: number): void {
  try {
    storage.setItem(key, String(Math.round(width)));
  } catch (error) {
    console.error("Could not remember the panel width.", error);
  }
}
