import {
  type CollisionDetection,
  closestCenter,
  type DragEndEvent,
  PointerSensor,
  pointerWithin,
  useSensor,
  useSensors,
} from "@dnd-kit/core";

import { orderBots } from "~/api/client";
import type { ChatList } from "~/features/chats/chat-list";
import { botsAfterOrder, orderAfterDrop } from "~/features/chats/chat-order";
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

function saveOrder(list: ChatList, event: DragEndEvent) {
  if (event.over === null) return;
  const order = orderAfterDrop(list, String(event.active.id), String(event.over.id));
  if (order === null) return;
  const before = useBotsStore.getState().bots;
  replaceBots(botsAfterOrder(before, order));
  orderBots(order).catch((error: unknown) => {
    console.error("Could not save the bot order.", error);
    replaceBots(before);
  });
}

export function useChatDrag(list: ChatList) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: dragStartDistance } }),
  );
  return {
    sensors,
    onDragEnd: (event: DragEndEvent) => {
      ignoreTheClickAfterDrop();
      saveOrder(list, event);
    },
    onDragCancel: ignoreTheClickAfterDrop,
  };
}
