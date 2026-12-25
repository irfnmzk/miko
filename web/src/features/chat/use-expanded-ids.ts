import { useCallback, useState } from "react";

export function useExpandedIds() {
  const [expandedIds, setExpandedIds] = useState<ReadonlySet<string>>(() => new Set());

  const expand = useCallback((id: string) => {
    setExpandedIds((current) => {
      if (current.has(id)) return current;
      return new Set([...current, id]);
    });
  }, []);

  const toggle = useCallback((id: string) => {
    setExpandedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }, []);

  return { expandedIds, expand, toggle };
}
