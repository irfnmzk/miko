import type { ReactNode } from "react";

import { SignInScreen } from "~/features/auth/sign-in-screen";
import { useSignInOnOpen } from "~/features/auth/use-sign-in-on-open";

export function AuthGate({ children }: { children: ReactNode }) {
  const state = useSignInOnOpen();
  if (state === "checking") return null;
  if (state === "signed-out") return <SignInScreen />;
  return children;
}
