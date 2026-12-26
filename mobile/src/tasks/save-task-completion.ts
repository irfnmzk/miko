import { TaskDone, TaskNeedsYou, TaskTodo, type Task, type TaskState } from "~/api/types";

import type { Connection } from "@/api/connection";
import { finishTask, reopenTask } from "@/api/endpoints";
import { liveOf, replaceTasks } from "@/live/live-store";

function replaceTaskState(server: string, task: Task, state: TaskState): void {
  const tasks = liveOf(server).tasksByBot[task.botId];
  if (tasks === undefined) return;
  replaceTasks(
    server,
    task.botId,
    tasks.map((known) => (known.id === task.id ? Object.assign({}, known, { state }) : known)),
  );
}

function currentTask(server: string, task: Task): Task {
  return liveOf(server).tasksByBot[task.botId]?.find((known) => known.id === task.id) ?? task;
}

async function saveTaskState(
  connection: Connection,
  task: Task,
  state: TaskState,
  request: (connection: Connection, taskId: string) => Promise<void>,
): Promise<void> {
  const before = currentTask(connection.server, task);
  replaceTaskState(connection.server, before, state);
  try {
    await request(connection, before.id);
  } catch (failure) {
    replaceTaskState(connection.server, before, before.state);
    throw failure;
  }
}

export function reopenedTaskState(task: Task): TaskState {
  return task.thread === undefined ? TaskTodo : TaskNeedsYou;
}

export async function markTaskDone(connection: Connection, task: Task): Promise<void> {
  await saveTaskState(connection, task, TaskDone, finishTask);
}

export async function markTaskNotDone(connection: Connection, task: Task): Promise<void> {
  await saveTaskState(connection, task, reopenedTaskState(task), reopenTask);
}
