/* Jobs that run on the server for a while. */
import { get } from './api';

export interface Task {
  key: string;
  name: string;
  about: string;
  manual: boolean;
  running: boolean;
  progress: number;
  next: number;
  last?: number;
}
export interface TaskRun {
  id: number;
  task: string;
  reason: string;
  status: string;
  summary: string;
  log?: string;
  started: number;
  ended: number | null;
}

/* waits until a job is over and gives its result; "see" gets the progress from 0 to 1 on the way */
export async function untilDone(key: string, see: (p: number) => void): Promise<TaskRun> {
  for (;;) {
    const t = (await get<Task[]>('api/tasks')).find((x) => x.key === key);
    if (!t?.running) break;
    see(t.progress || 0);
    await new Promise((r) => setTimeout(r, 700));
  }
  return (await get<TaskRun[]>('api/tasks/runs?task=' + key))[0];
}
