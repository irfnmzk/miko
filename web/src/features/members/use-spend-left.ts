import { useHarnessCatalogs } from "~/features/composer/use-harness-catalogs";
import { tightestSpendLeft } from "~/features/members/limits-text";
import { useMeStore } from "~/state/me-store";

export function useSpendLeft() {
  const me = useMeStore((state) => state.me);
  const harnesses = useHarnessCatalogs();
  return me === null ? null : tightestSpendLeft(harnesses, me.usage, me.limits);
}
