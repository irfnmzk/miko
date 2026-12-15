import { create } from "zustand";

export type AuthState = "checking" | "signed-in" | "signed-out";

interface AuthStore {
  state: AuthState;
  problem: string;
  desktopSetup: boolean;
}

export const useAuthStore = create<AuthStore>(() => ({
  state: "checking",
  problem: "",
  desktopSetup: false,
}));

export function markSignedIn() {
  useAuthStore.setState({ state: "signed-in", problem: "" });
}

export function markSignedOut(problem = "") {
  useAuthStore.setState({ state: "signed-out", problem });
}

export function askWhereMikoRuns() {
  useAuthStore.setState({ state: "signed-out", problem: "", desktopSetup: true });
}

export function showAuthProblem(problem: string) {
  useAuthStore.setState({ problem });
}
