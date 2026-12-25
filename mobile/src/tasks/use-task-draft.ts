import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useState } from "react";

import { describeError } from "@/api/connection";
import { openTaskThread } from "@/api/endpoints";
import { upsertTask } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { taskChatRoute } from "@/tasks/task-chat-route";
import { useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes, "TaskDraft">;

export function useTaskDraft(taskId: string) {
  const navigation = useNavigation<Navigation>();
  const connection = useConnection();
  const [text, setText] = useState("");
  const [sending, setSending] = useState(false);
  const [error, setError] = useState("");

  async function send(): Promise<void> {
    if (text.trim() === "" || sending) return;
    setSending(true);
    setError("");
    try {
      const task = await openTaskThread(connection, taskId, text.trim());
      upsertTask(connection.server, task);
      const chat = taskChatRoute(connection.server, task);
      if (chat === null) throw new Error("The thread didn't start.");
      navigation.replace("Chat", chat);
    } catch (failure) {
      setError(describeError(failure, "Couldn't start the thread."));
    } finally {
      setSending(false);
    }
  }

  return { text, setText, sending, error, send };
}
