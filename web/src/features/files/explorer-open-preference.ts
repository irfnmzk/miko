const explorerOpenStorageKey = "miko.fileExplorerOpen";

export function readExplorerOpen(storage: Storage): boolean {
  return storage.getItem(explorerOpenStorageKey) !== "false";
}

export function writeExplorerOpen(storage: Storage, open: boolean): void {
  try {
    storage.setItem(explorerOpenStorageKey, open ? "true" : "false");
  } catch (error) {
    console.error("Could not remember the file explorer.", error);
  }
}
