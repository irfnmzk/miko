import { Link } from "@tanstack/react-router";
import { MessagesSquareIcon } from "lucide-react";

import type { Item, ThreadMention } from "~/api/types";
import { ThreadEventRequest } from "~/api/types";
import { threadEventVerb } from "~/features/chat/thread-event-text";

function ThreadRequestLine({ text }: { text: string }) {
  return (
    <p className="mx-auto flex max-w-[85%] items-start justify-center gap-1.5 text-xs text-muted-foreground">
      <MessagesSquareIcon aria-hidden className="mt-px size-3.5 shrink-0" />
      <span className="line-clamp-2 min-w-0" title={text} dir="auto">
        From the main chat: {text}
      </span>
    </p>
  );
}

function ThreadChangeLine({ thread }: { thread: ThreadMention }) {
  return (
    <p className="flex w-full justify-center text-xs text-muted-foreground">
      <Link
        to="/bots/$botId/threads/$threadId"
        params={{ botId: thread.botId, threadId: thread.id }}
        search={{ from: "main" }}
        className="inline-flex min-w-0 items-center gap-1.5 rounded-sm outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      >
        <MessagesSquareIcon aria-hidden className="size-3.5 shrink-0" />
        <span className="min-w-0 truncate">
          <span className="font-medium">{thread.title}</span> {threadEventVerb(thread)}
        </span>
      </Link>
    </p>
  );
}

export function ThreadEventRow({ item, thread }: { item: Item; thread: ThreadMention }) {
  if (thread.event === ThreadEventRequest) return <ThreadRequestLine text={item.text} />;
  return <ThreadChangeLine thread={thread} />;
}
