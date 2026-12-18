import { ThreadPane } from "~/features/threads/thread-pane";
import { useCloseGroupThreadPane } from "~/features/groups/use-close-group-thread-pane";
import { useBot } from "~/state/bots-store";

export function GroupThreadPane({ groupId, paneKey }: { groupId: string; paneKey: string }) {
  const [, botId = "", threadId = ""] = paneKey.split(":");
  const bot = useBot(botId);
  const close = useCloseGroupThreadPane(groupId);
  if (bot === null) return null;
  return <ThreadPane bot={bot} threadId={threadId} onClose={close} />;
}
