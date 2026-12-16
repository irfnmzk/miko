import type { ReactNode } from "react";

import { MeGate } from "~/features/auth/me-gate";
import { SignInScreen } from "~/features/auth/sign-in-screen";
import { useSignInOnOpen } from "~/features/auth/use-sign-in-on-open";

export function AuthGate({ children }: { children: ReactNode }) {
  const state = useSignInOnOpen();
  if (state === "checking") return null;
  if (state === "signed-out") return <SignInScreen />;
  return <MeGate>{children}</MeGate>;
}
