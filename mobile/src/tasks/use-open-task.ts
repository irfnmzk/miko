import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";

import type { Task } from "~/api/types";

import type { Routes } from "@/navigation/routes";

type Navigation = NativeStackNavigationProp<Routes>;

export function useOpenTask() {
  const navigation = useNavigation<Navigation>();

  return function open(server: string, task: Task): void {
    if (task.thread) {
      navigation.push("Chat", {
        server,
        sessionId: task.thread.sessionId,
        botId: task.botId,
        title: task.title,
      });
      return;
    }
    navigation.push("TaskDraft", { server, botId: task.botId, taskId: task.id, title: task.title });
  };
}
