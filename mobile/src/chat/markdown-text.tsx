import { Image, Linking } from "react-native";
import { EnrichedMarkdownText, type MarkdownStyle } from "react-native-enriched-markdown";

import { findTask, taskIdOfHref } from "~/features/tasks/task-link";

import { keepInlineCodeTogether } from "@/chat/inline-code";
import { useLive } from "@/live/use-live";
import { useOpenTask } from "@/tasks/use-open-task";
import { useServer } from "@/workspaces/server-context";
import { useTokenColor } from "@/ui/use-token-color";

import taskLinkIcon from "../../assets/icons/task-link.png";

const taskLinkIconUri = Image.resolveAssetSource(taskLinkIcon)?.uri ?? "";

function useMarkdownStyle(): MarkdownStyle {
  const text = useTokenColor("text-foreground");
  const muted = useTokenColor("bg-muted");
  const link = useTokenColor("text-primary");
  const info = useTokenColor("text-status-ready");
  const font = { fontFamily: "Inter" };
  const body = { ...font, fontSize: 16, lineHeight: 23, color: text };
  return {
    paragraph: body,
    list: body,
    h1: { ...font, fontSize: 21, color: text },
    h2: { ...font, fontSize: 18, color: text },
    h3: { ...font, fontSize: 16, color: text },
    link: { color: link },
    linkVariants: {
      "^task:": {
        color: info,
        underline: true,
        pill: {
          iconUri: taskLinkIconUri,
          iconTintColor: info,
          borderWidth: 0,
          borderRadius: 4,
          paddingHorizontal: 0,
          paddingVertical: 0,
        },
      },
    },
    code: { color: text, backgroundColor: muted, borderColor: "transparent" },
    codeBlock: { color: text, backgroundColor: muted, fontSize: 13 },
  };
}

export function MarkdownText(props: { text: string }) {
  const markdownStyle = useMarkdownStyle();
  const tasksByBot = useLive((live) => live.tasksByBot);
  const openTask = useOpenTask();
  const server = useServer();

  function openLink(url: string): void {
    const taskId = taskIdOfHref(url);
    if (taskId === null) {
      void Linking.openURL(url);
      return;
    }
    const task = findTask(tasksByBot, taskId);
    if (task !== null) openTask(server, task);
  }

  return (
    <EnrichedMarkdownText
      markdown={keepInlineCodeTogether(props.text)}
      flavor="github"
      markdownStyle={markdownStyle}
      onLinkPress={(event) => openLink(event.url)}
    />
  );
}
