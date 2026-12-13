import type { PointerEvent } from "react";

export interface ResizeBounds {
  readonly min: number;
  readonly max: number;
}

export interface ResizeSession {
  width: number;
  edge: "left" | "right";
  bounds: ResizeBounds;
  resize: (width: number) => number;
  finish: (width: number, moved: boolean) => void;
  cleanup?: (committed: boolean) => void;
}

interface ActiveDrag {
  session: ResizeSession;
  target: HTMLElement;
  pointerId: number;
  startX: number;
  pendingX: number;
  width: number;
  moved: boolean;
  frame: number | null;
  onBlur: () => void;
}

export function clampToBounds(width: number, bounds: ResizeBounds): number {
  return Math.max(bounds.min, Math.min(bounds.max, width));
}

export function draggedWidth(
  startWidth: number,
  startX: number,
  pointerX: number,
  edge: "left" | "right",
): number {
  const delta = (pointerX - startX) * (edge === "left" ? -1 : 1);
  return startWidth + delta;
}

export function createResizeDrag() {
  let drag: ActiveDrag | null = null;

  const flush = () => {
    const active = drag;
    if (!active) return;
    const rawWidth = draggedWidth(
      active.session.width,
      active.startX,
      active.pendingX,
      active.session.edge,
    );
    if (Math.abs(rawWidth - active.session.width) > 2) active.moved = true;
    active.width = active.session.resize(clampToBounds(rawWidth, active.session.bounds));
  };

  const finish = (commit: boolean) => {
    const active = drag;
    if (!active) return;
    if (active.frame !== null) cancelAnimationFrame(active.frame);
    const ownerDocument = active.target.ownerDocument;
    ownerDocument.defaultView?.removeEventListener("blur", active.onBlur);
    if (commit) flush();
    drag = null;
    if (active.target.hasPointerCapture(active.pointerId)) {
      active.target.releasePointerCapture(active.pointerId);
    }
    ownerDocument.body.style.removeProperty("cursor");
    ownerDocument.body.style.removeProperty("user-select");
    active.session.cleanup?.(commit);
    if (commit) active.session.finish(active.width, active.moved);
  };

  const finishOnBlur = () => finish(true);

  const end = (event: PointerEvent<HTMLElement>, usePosition: boolean) => {
    const active = drag;
    if (!active || active.pointerId !== event.pointerId) return;
    event.preventDefault();
    if (usePosition) active.pendingX = event.clientX;
    finish(true);
  };

  return {
    ref: (node: HTMLElement | null) => (node === null ? undefined : () => finish(false)),
    refresh: (bounds: ResizeBounds) => {
      if (!drag) return;
      drag.session.bounds = bounds;
      flush();
    },
    begin: (
      event: PointerEvent<HTMLElement>,
      start: (event: PointerEvent<HTMLElement>) => ResizeSession,
    ) => {
      if (event.button !== 0 || drag) return;
      const session = start(event);
      event.currentTarget.setPointerCapture(event.pointerId);
      event.preventDefault();
      event.stopPropagation();
      const onBlur = finishOnBlur;
      const ownerDocument = event.currentTarget.ownerDocument;
      ownerDocument.defaultView?.addEventListener("blur", onBlur);
      drag = {
        session,
        target: event.currentTarget,
        pointerId: event.pointerId,
        startX: event.clientX,
        pendingX: event.clientX,
        width: session.width,
        moved: false,
        frame: null,
        onBlur,
      };
      ownerDocument.body.style.cursor = "col-resize";
      ownerDocument.body.style.userSelect = "none";
    },
    onPointerMove: (event: PointerEvent<HTMLElement>) => {
      const active = drag;
      if (!active || active.pointerId !== event.pointerId) return;
      event.preventDefault();
      active.pendingX = event.clientX;
      if (active.frame !== null) return;
      active.frame = requestAnimationFrame(() => {
        active.frame = null;
        flush();
      });
    },
    onPointerUp: (event: PointerEvent<HTMLElement>) => end(event, true),
    onPointerCancel: (event: PointerEvent<HTMLElement>) => end(event, false),
    onLostPointerCapture: (event: PointerEvent<HTMLElement>) => end(event, false),
  };
}
