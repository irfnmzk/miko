import { create } from "zustand";

import { errorDetails } from "~/features/crash/error-report";

const keptErrors = 5;

interface RecentErrorsStore {
  errors: string[];
}

export const useRecentErrorsStore = create<RecentErrorsStore>(() => ({ errors: [] }));

export function rememberError(error: unknown) {
  const text = errorDetails(error);
  useRecentErrorsStore.setState((store) => ({
    errors: [...store.errors, text].slice(-keptErrors),
  }));
}

export function recordPageErrors(target: Window) {
  target.addEventListener("error", (event) => {
    rememberError(event.error ?? event.message);
  });
  target.addEventListener("unhandledrejection", (event) => {
    rememberError(event.reason);
  });
}
