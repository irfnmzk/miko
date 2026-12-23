import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useState } from "react";

import { describeError } from "@/api/connection";
import { openTaskThread } from "@/api/endpoints";
import { upsertTask } from "@/live/live-store";
import type { Routes } from "@/navigation/routes";
import { useConnection } from "@/workspaces/server-context";

type Navigation = NativeStackNavigationProp<Routes, "TaskDraft">;

export function useTaskDraft(taskId: string, title: string) {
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
      const sessionId = task.thread?.sessionId;
      if (sessionId === undefined) throw new Error("The thread didn't start.");
      navigation.replace("Chat", {
        server: connection.server,
        sessionId,
        botId: task.botId,
        title,
      });
    } catch (failure) {
      setError(describeError(failure, "Couldn't start the thread."));
    } finally {
      setSending(false);
    }
  }

  return { text, setText, sending, error, send };
}
