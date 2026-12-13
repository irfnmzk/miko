import { type KeyboardEvent, useState } from "react";

export function useDisclosure(canExpand: boolean, label: string) {
  const [expanded, setExpanded] = useState(false);
  const isOpen = canExpand && expanded;

  function toggle() {
    setExpanded((current) => !current);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.target !== event.currentTarget) return;
    if (event.key !== "Enter" && event.key !== " ") return;
    event.preventDefault();
    toggle();
  }

  const toggleProps = canExpand
    ? {
        role: "button" as const,
        tabIndex: 0,
        "aria-label": label,
        "aria-expanded": isOpen,
        onKeyDown: handleKeyDown,
      }
    : undefined;

  return { expanded: isOpen, toggle: canExpand ? toggle : undefined, toggleProps };
}
