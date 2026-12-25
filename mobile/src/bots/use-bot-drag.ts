import { useMemo, useRef, useState } from "react";
import { useWindowDimensions } from "react-native";
import { useSharedValue } from "react-native-reanimated";

import type { Bot } from "~/api/types";

import {
  bottomOf,
  dropPlaceAt,
  type DropPlace,
  layoutVersion,
  type PlacedRow,
  placeRows,
} from "@/bots/bot-drag-layout";
import { botListRows } from "@/bots/bot-list-rows";
import type { GroupPlace } from "@/bots/bot-order";
import { useEdgeScroll } from "@/bots/use-edge-scroll";
import { useLiveStore } from "@/live/live-store";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

interface BotDrag {
  server: string;
  rowKey: string;
  version: string;
  startY: number;
  place: DropPlace | null;
}

interface BotDragOptions {
  coveredBottom: number;
  onDrop: (server: string, botId: string, place: GroupPlace) => void;
}

function draggedBot(source: PlacedRow | null): Bot | null {
  return source?.row.kind === "bot" ? source.row.bot : null;
}

export function useBotDrag(options: BotDragOptions) {
  const workspaces = useWorkspacesStore((state) => state.workspaces);
  const byServer = useLiveStore((state) => state.byServer);
  const { fontScale } = useWindowDimensions();
  const [drag, setDrag] = useState<BotDrag | null>(null);
  const translation = useRef(0);
  const previewTop = useSharedValue(0);

  const version = useMemo(
    () => layoutVersion(botListRows(workspaces, byServer), fontScale),
    [workspaces, byServer, fontScale],
  );
  const active = drag?.version === version ? drag : null;
  const draggingServer = active?.server ?? null;
  const rows = useMemo(
    () => placeRows(botListRows(workspaces, byServer, draggingServer), fontScale),
    [workspaces, byServer, draggingServer, fontScale],
  );
  const source = rows.find(({ row }) => row.key === active?.rowKey) ?? null;

  const scroll = useEdgeScroll({
    contentHeight: bottomOf(rows.at(-1)),
    coveredBottom: options.coveredBottom,
    onScrolled: showPlace,
  });

  function placeUnder(current: BotDrag, dragged: PlacedRow): DropPlace | null {
    const fingerY = current.startY + translation.current;
    return dropPlaceAt(rows, dragged, fingerY + scroll.viewport.current.offset);
  }

  function movePreview(startY: number, height: number) {
    const top = startY + translation.current - height / 2;
    const lowest = Math.max(0, scroll.viewport.current.height - height);
    previewTop.set(Math.max(0, Math.min(lowest, top)));
  }

  function showPlace() {
    if (active === null || source === null) return;
    const place = placeUnder(active, source);
    if (place?.insertionOffset === active.place?.insertionOffset) return;
    setDrag({ ...active, place });
  }

  function start(placed: PlacedRow) {
    const startY = placed.offset + placed.height / 2 - scroll.viewport.current.offset;
    translation.current = 0;
    movePreview(startY, placed.height);
    setDrag({ server: placed.row.server, rowKey: placed.row.key, version, startY, place: null });
  }

  function move(translationY: number) {
    if (active === null || source === null) return;
    translation.current = translationY;
    movePreview(active.startY, source.height);
    scroll.follow(active.startY + translationY);
    showPlace();
  }

  function end(translationY: number, cancelled: boolean) {
    scroll.stop();
    setDrag(null);
    const bot = draggedBot(source);
    if (cancelled || active === null || source === null || bot === null) return;
    translation.current = translationY;
    const place = placeUnder(active, source);
    if (place !== null) options.onDrop(active.server, bot.id, place);
  }

  function handlersOf(placed: PlacedRow) {
    const { key } = placed.row;
    return {
      onDragStart: () => {
        if (active === null) start(placed);
      },
      onDragMove: (translationY: number) => {
        if (active?.rowKey === key) move(translationY);
      },
      onDragEnd: (translationY: number, cancelled: boolean) => {
        if (drag?.rowKey === key) end(translationY, cancelled);
      },
    };
  }

  return {
    rows,
    source,
    bot: draggedBot(source),
    insertion: active?.place?.insertionOffset ?? null,
    previewTop,
    list: scroll.list,
    onLayout: scroll.onLayout,
    onScroll: scroll.onScroll,
    handlersOf,
  };
}
