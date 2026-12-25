import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";

import type { Task } from "~/api/types";

import type { Routes } from "@/navigation/routes";
import { taskChatRoute } from "@/tasks/task-chat-route";

type Navigation = NativeStackNavigationProp<Routes>;

export function useOpenTask() {
  const navigation = useNavigation<Navigation>();

  return function open(server: string, task: Task): void {
    const chat = taskChatRoute(server, task);
    if (chat) {
      navigation.push("Chat", chat);
      return;
    }
    navigation.push("TaskDraft", { server, botId: task.botId, taskId: task.id, title: task.title });
  };
}
