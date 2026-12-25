type Task = () => Promise<void>;

export function latestTaskRunner(): (task: Task) => Promise<boolean> {
  let waiting: Task | null = null;
  let running = false;

  async function runWaiting(): Promise<void> {
    if (waiting === null) return;
    const next = waiting;
    waiting = null;
    await next();
    await runWaiting();
  }

  return async function run(task: Task): Promise<boolean> {
    waiting = task;
    if (running) return false;
    running = true;
    try {
      await runWaiting();
    } finally {
      running = false;
    }
    return true;
  };
}
