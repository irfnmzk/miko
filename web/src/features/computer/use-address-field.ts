import { type KeyboardEvent, useState } from "react";

import { addressToUrl } from "~/features/computer/browser-state";

export function useAddressField(url: string, navigate: (url: string) => void) {
  const [draft, setDraft] = useState<string | null>(null);

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "Escape") {
      event.stopPropagation();
      setDraft(null);
      event.currentTarget.blur();
      return;
    }
    if (event.key !== "Enter") return;
    const target = addressToUrl(event.currentTarget.value);
    if (target === null) return;
    navigate(target);
    setDraft(null);
    event.currentTarget.blur();
  }

  return {
    value: draft ?? url,
    onChange: (value: string) => setDraft(value),
    onBlur: () => setDraft(null),
    onKeyDown: handleKeyDown,
  };
}
