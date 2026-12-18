import type { ReactNode } from "react";

import { MeGate } from "~/features/auth/me-gate";
import { SignInScreen } from "~/features/auth/sign-in-screen";
import { UnreachableScreen } from "~/features/auth/unreachable-screen";
import { useSignInOnOpen } from "~/features/auth/use-sign-in-on-open";
import { useAuthStore } from "~/state/auth-store";

export function AuthGate({ children }: { children: ReactNode }) {
  const state = useSignInOnOpen();
  const unreachable = useAuthStore((store) => store.unreachable);
  if (state === "checking") return null;
  if (unreachable !== "") return <UnreachableScreen server={unreachable} />;
  if (state === "signed-out") return <SignInScreen />;
  return <MeGate>{children}</MeGate>;
}
