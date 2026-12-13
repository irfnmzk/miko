import type { PointerEvent } from "react";

export interface ResizeBounds {
  readonly min: number;
  readonly max: number;
}

export type ResizeEdge = "left" | "right" | "top";

export interface ResizeHandlers {
  readonly ref: (node: HTMLElement | null) => (() => void) | undefined;
  readonly onPointerDown: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerMove: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerUp: (event: PointerEvent<HTMLElement>) => void;
  readonly onPointerCancel: (event: PointerEvent<HTMLElement>) => void;
  readonly onLostPointerCapture: (event: PointerEvent<HTMLElement>) => void;
}

export interface ResizeSession {
  size: number;
  edge: ResizeEdge;
  bounds: ResizeBounds;
  resize: (size: number) => number;
  finish: (size: number, moved: boolean) => void;
  cleanup?: (committed: boolean) => void;
}

interface ActiveDrag {
  session: ResizeSession;
  target: HTMLElement;
  pointerId: number;
  startPosition: number;
  pendingPosition: number;
  size: number;
  moved: boolean;
  frame: number | null;
  onBlur: () => void;
}

export function clampToBounds(size: number, bounds: ResizeBounds): number {
  return Math.max(bounds.min, Math.min(bounds.max, size));
}

export function draggedSize(
  startSize: number,
  startPosition: number,
  currentPosition: number,
  edge: ResizeEdge,
): number {
  const growsTowardPointer = edge === "right";
  const delta = (currentPosition - startPosition) * (growsTowardPointer ? 1 : -1);
  return startSize + delta;
}

function pointerPosition(event: PointerEvent<HTMLElement>, edge: ResizeEdge): number {
  return edge === "top" ? event.clientY : event.clientX;
}

function resizeCursor(edge: ResizeEdge): string {
  return edge === "top" ? "row-resize" : "col-resize";
}

export function createResizeDrag() {
  let drag: ActiveDrag | null = null;

  const flush = () => {
    const active = drag;
    if (!active) return;
    const rawSize = draggedSize(
      active.session.size,
      active.startPosition,
      active.pendingPosition,
      active.session.edge,
    );
    if (Math.abs(rawSize - active.session.size) > 2) active.moved = true;
    active.size = active.session.resize(clampToBounds(rawSize, active.session.bounds));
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
    if (commit) active.session.finish(active.size, active.moved);
  };

  const finishOnBlur = () => finish(true);

  const end = (event: PointerEvent<HTMLElement>, usePosition: boolean) => {
    const active = drag;
    if (!active || active.pointerId !== event.pointerId) return;
    event.preventDefault();
    if (usePosition) active.pendingPosition = pointerPosition(event, active.session.edge);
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
        startPosition: pointerPosition(event, session.edge),
        pendingPosition: pointerPosition(event, session.edge),
        size: session.size,
        moved: false,
        frame: null,
        onBlur,
      };
      ownerDocument.body.style.cursor = resizeCursor(session.edge);
      ownerDocument.body.style.userSelect = "none";
    },
    onPointerMove: (event: PointerEvent<HTMLElement>) => {
      const active = drag;
      if (!active || active.pointerId !== event.pointerId) return;
      event.preventDefault();
      active.pendingPosition = pointerPosition(event, active.session.edge);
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
