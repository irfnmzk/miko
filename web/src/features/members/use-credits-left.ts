import { creditsLeft } from "~/features/members/limits-text";
import { useMeStore } from "~/state/me-store";

export function useCreditsLeft() {
  const me = useMeStore((state) => state.me);
  return me === null ? null : creditsLeft(me.usage, me.limits);
}
