import {
  type CollisionDetection,
  closestCenter,
  type DragEndEvent,
  type DragOverEvent,
  type DragStartEvent,
  PointerSensor,
  pointerWithin,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import { useRef, useState } from "react";

import { orderBots } from "~/api/client";
import type { Bot } from "~/api/types";
import type { ChatList } from "~/features/chats/chat-list";
import {
  botInList,
  botsAfterOrder,
  listAfterMove,
  orderAfterDrag,
} from "~/features/chats/chat-order";
import { replaceBots, useBotsStore } from "~/state/bots-store";

const dragStartDistance = 6;
const clickAfterDropMs = 150;

function swallowClick(event: MouseEvent) {
  event.preventDefault();
  event.stopPropagation();
}

function ignoreTheClickAfterDrop() {
  window.addEventListener("click", swallowClick, { capture: true, once: true });
  setTimeout(
    () => window.removeEventListener("click", swallowClick, { capture: true }),
    clickAfterDropMs,
  );
}

function isGroupId(id: string | number): boolean {
  return String(id).startsWith("group:");
}

export const chatCollisions: CollisionDetection = (args) => {
  const hits = pointerWithin(args);
  const row = hits.find((hit) => !isGroupId(hit.id));
  if (row) return [row];
  if (hits.length > 0) return hits.slice(0, 1);
  return closestCenter(args);
};

function isBelowOver(event: DragOverEvent): boolean {
  const dragged = event.active.rect.current.translated;
  if (dragged === null || event.over === null) return false;
  const draggedMiddle = dragged.top + dragged.height / 2;
  return draggedMiddle > event.over.rect.top + event.over.rect.height / 2;
}

function saveOrder(before: ChatList, during: ChatList, event: DragEndEvent) {
  if (event.over === null) return;
  const order = orderAfterDrag(before, during, String(event.active.id), String(event.over.id));
  if (order === null) return;
  const bots = useBotsStore.getState().bots;
  replaceBots(botsAfterOrder(bots, order));
  orderBots(order).catch((error: unknown) => {
    console.error("Could not save the bot order.", error);
    replaceBots(bots);
  });
}

export function useChatDrag(list: ChatList) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: dragStartDistance } }),
  );
  const [draft, setDraft] = useState<ChatList | null>(null);
  const [activeId, setActiveId] = useState<string | null>(null);
  const justMoved = useRef(false);
  const shown = draft ?? list;

  function finish() {
    setDraft(null);
    setActiveId(null);
    ignoreTheClickAfterDrop();
  }

  function moveAcrossGroups(event: DragOverEvent) {
    if (event.over === null || justMoved.current) return;
    const moved = listAfterMove(
      shown,
      String(event.active.id),
      String(event.over.id),
      isBelowOver(event),
    );
    if (moved === shown) return;
    justMoved.current = true;
    requestAnimationFrame(() => {
      justMoved.current = false;
    });
    setDraft(moved);
  }

  const activeBot: Bot | null = activeId === null ? null : botInList(shown, activeId);

  return {
    sensors,
    list: shown,
    activeBot,
    onDragStart: (event: DragStartEvent) => {
      setActiveId(String(event.active.id));
      setDraft(list);
    },
    onDragOver: moveAcrossGroups,
    onDragEnd: (event: DragEndEvent) => {
      saveOrder(list, shown, event);
      finish();
    },
    onDragCancel: finish,
  };
}
