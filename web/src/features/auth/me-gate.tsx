import type { ReactNode } from "react";

import { OnboardingScreen } from "~/features/auth/onboarding-screen";
import { useLoadMe } from "~/features/auth/use-load-me";

export function MeGate({ children }: { children: ReactNode }) {
  const { me, status } = useLoadMe();
  if (status === "loading") return null;
  if (me !== null && me.name === "") return <OnboardingScreen me={me} />;
  return children;
}
