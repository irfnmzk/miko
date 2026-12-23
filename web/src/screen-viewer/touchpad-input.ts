import {
  type Bounds,
  holdToDragMs,
  movedPointer,
  type Point,
  tapOf,
  travelled,
} from "~/screen-viewer/touchpad";

const leftButton = 1;
const rightButton = 2;

interface Gesture {
  fingers: number;
  start: Point;
  last: Point;
  startedAt: number;
  travel: number;
  dragging: boolean;
  holdTimer: ReturnType<typeof setTimeout> | undefined;
}

function centerOf(touches: TouchList): Point {
  let x = 0;
  let y = 0;
  for (const touch of touches) {
    x += touch.clientX;
    y += touch.clientY;
  }
  return { x: x / touches.length, y: y / touches.length };
}

function boundsOf(canvas: HTMLCanvasElement): Bounds {
  const rect = canvas.getBoundingClientRect();
  return { left: rect.left, top: rect.top, right: rect.right, bottom: rect.bottom };
}

export class Touchpad {
  private pointer: Point = { x: 0, y: 0 };
  private gesture: Gesture | null = null;
  private enabled = false;

  constructor(
    private readonly pad: HTMLElement,
    private readonly canvas: () => HTMLCanvasElement | null,
  ) {
    pad.addEventListener("touchstart", (event) => this.start(event), { passive: false });
    pad.addEventListener("touchmove", (event) => this.move(event), { passive: false });
    pad.addEventListener("touchend", (event) => this.end(event), { passive: false });
    pad.addEventListener("touchcancel", (event) => this.end(event), { passive: false });
  }

  setEnabled(enabled: boolean): void {
    this.enabled = enabled;
    this.pad.style.display = enabled ? "block" : "none";
    const canvas = this.canvas();
    if (enabled && canvas !== null) {
      const bounds = boundsOf(canvas);
      this.pointer = { x: (bounds.left + bounds.right) / 2, y: (bounds.top + bounds.bottom) / 2 };
    }
  }

  private start(event: TouchEvent): void {
    event.preventDefault();
    if (!this.enabled) return;
    const center = centerOf(event.touches);
    if (this.gesture !== null) {
      this.gesture.fingers = Math.max(this.gesture.fingers, event.touches.length);
      this.gesture.last = center;
      clearTimeout(this.gesture.holdTimer);
      return;
    }
    this.gesture = {
      fingers: event.touches.length,
      start: center,
      last: center,
      startedAt: Date.now(),
      travel: 0,
      dragging: false,
      holdTimer: setTimeout(() => this.beginDrag(), holdToDragMs),
    };
  }

  private beginDrag(): void {
    if (this.gesture === null || this.gesture.fingers !== 1 || this.gesture.travel > 10) return;
    this.gesture.dragging = true;
    this.send("mousedown", leftButton);
  }

  private move(event: TouchEvent): void {
    event.preventDefault();
    const gesture = this.gesture;
    const canvas = this.canvas();
    if (gesture === null || canvas === null) return;
    const center = centerOf(event.touches);
    const delta = { x: center.x - gesture.last.x, y: center.y - gesture.last.y };
    gesture.last = center;
    gesture.travel = Math.max(gesture.travel, travelled(gesture.start, center));
    if (gesture.travel > 10) clearTimeout(gesture.holdTimer);
    if (event.touches.length >= 2) {
      this.scroll(delta.y);
      return;
    }
    this.pointer = movedPointer(this.pointer, delta, boundsOf(canvas));
    this.send("mousemove", gesture.dragging ? leftButton : 0);
  }

  private end(event: TouchEvent): void {
    event.preventDefault();
    const gesture = this.gesture;
    if (gesture === null || event.touches.length > 0) return;
    this.gesture = null;
    clearTimeout(gesture.holdTimer);
    if (gesture.dragging) {
      this.send("mouseup", 0);
      return;
    }
    const tap = tapOf({
      fingers: gesture.fingers,
      travel: gesture.travel,
      durationMs: Date.now() - gesture.startedAt,
    });
    if (tap === null) return;
    this.send("mousedown", tap === "left" ? leftButton : rightButton);
    this.send("mouseup", 0);
  }

  private scroll(fingerDelta: number): void {
    const canvas = this.canvas();
    if (canvas === null || fingerDelta === 0) return;
    canvas.dispatchEvent(
      new WheelEvent("wheel", {
        clientX: this.pointer.x,
        clientY: this.pointer.y,
        deltaY: -fingerDelta * 2,
        bubbles: true,
        cancelable: true,
      }),
    );
  }

  private send(type: "mousedown" | "mouseup" | "mousemove", buttons: number): void {
    const canvas = this.canvas();
    if (canvas === null) return;
    const target: EventTarget = type === "mouseup" ? window : canvas;
    target.dispatchEvent(
      new MouseEvent(type, {
        clientX: this.pointer.x,
        clientY: this.pointer.y,
        buttons,
        button: buttons === rightButton ? 2 : 0,
        bubbles: true,
        cancelable: true,
      }),
    );
  }
}
