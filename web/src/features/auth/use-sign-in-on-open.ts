import { useEffect } from "react";

import { signInOnOpen } from "~/features/auth/sign-in";
import { useAuthStore } from "~/state/auth-store";

export function useSignInOnOpen() {
  useEffect(() => {
    void signInOnOpen();
  }, []);
  return useAuthStore((store) => store.state);
}
