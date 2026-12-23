import { backspaceKey, keysymOf, typedChange } from "~/screen-viewer/typed-keys";

const resting = " ";

export class KeyboardInput {
  private composing = false;

  constructor(
    private readonly field: HTMLTextAreaElement,
    private readonly sendKey: (keysym: number) => void,
  ) {
    field.value = resting;
    field.addEventListener("compositionstart", () => {
      this.composing = true;
    });
    field.addEventListener("compositionend", () => {
      this.composing = false;
      this.flush();
    });
    field.addEventListener("input", () => {
      if (!this.composing) this.flush();
    });
  }

  show(): void {
    this.field.value = resting;
    this.field.focus();
  }

  hide(): void {
    this.field.blur();
  }

  private flush(): void {
    const change = typedChange(resting, this.field.value);
    for (let count = 0; count < change.deletions; count += 1) this.sendKey(backspaceKey);
    for (const character of change.text) this.sendKey(keysymOf(character));
    this.field.value = resting;
  }
}
