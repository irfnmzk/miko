import { useState } from "react";

export function useMachineSearch() {
  const [query, setQuery] = useState("");
  return { query, setQuery, clear: () => setQuery("") };
}
