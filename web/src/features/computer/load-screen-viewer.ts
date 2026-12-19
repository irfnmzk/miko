import type RFB from "@novnc/novnc";

export const screenViewerLoadLimitMs = 10_000;

export type ScreenViewer = typeof RFB;

export function loadWithin<Loaded>(load: () => Promise<Loaded>, limitMs: number): Promise<Loaded> {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => {
      reject(new Error(`Still loading after ${limitMs} ms.`));
    }, limitMs);
    load().then(
      (loaded) => {
        clearTimeout(timer);
        resolve(loaded);
      },
      (error: unknown) => {
        clearTimeout(timer);
        reject(error);
      },
    );
  });
}

export function loadScreenViewer(): Promise<ScreenViewer> {
  return loadWithin(
    () => import("@novnc/novnc").then((module) => module.default),
    screenViewerLoadLimitMs,
  );
}
