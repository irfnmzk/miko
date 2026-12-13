export function readStoredSize(storage: Storage, key: string): number | null {
  const value = Number(storage.getItem(key) ?? Number.NaN);
  return Number.isFinite(value) && value > 0 ? value : null;
}

export function writeStoredSize(storage: Storage, key: string, size: number): void {
  try {
    storage.setItem(key, String(Math.round(size)));
  } catch (error) {
    console.error("Could not remember the panel size.", error);
  }
}
