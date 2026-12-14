import { useEffect, useRef } from "react";

import { keysymForNamedKey, keysymsForText } from "~/features/computer/remote-keysym";

const enterInputTypes = new Set(["insertLineBreak", "insertParagraph"]);

export function useRemoteKeyboard(sendKeysym: (keysym: number) => void) {
  const inputRef = useRef<HTMLTextAreaElement | null>(null);

  useEffect(() => {
    const input = inputRef.current;
    if (input === null) return undefined;
    const send = (keysym: number | null) => {
      if (keysym !== null) sendKeysym(keysym);
    };
    const handleKeyDown = (event: KeyboardEvent) => {
      const keysym = keysymForNamedKey(event.key);
      if (keysym === null) return;
      event.preventDefault();
      send(keysym);
    };
    const handleBeforeInput = (event: InputEvent) => {
      if (event.inputType === "deleteContentBackward") {
        event.preventDefault();
        send(keysymForNamedKey("Backspace"));
        return;
      }
      if (enterInputTypes.has(event.inputType)) {
        event.preventDefault();
        send(keysymForNamedKey("Enter"));
      }
    };
    const handleInput = () => {
      for (const keysym of keysymsForText(input.value)) send(keysym);
      input.value = "";
    };
    input.addEventListener("keydown", handleKeyDown);
    input.addEventListener("beforeinput", handleBeforeInput);
    input.addEventListener("input", handleInput);
    return () => {
      input.removeEventListener("keydown", handleKeyDown);
      input.removeEventListener("beforeinput", handleBeforeInput);
      input.removeEventListener("input", handleInput);
    };
  }, [sendKeysym]);

  function openKeyboard() {
    inputRef.current?.focus();
  }

  return { inputRef, openKeyboard };
}
