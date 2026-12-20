import { PageQuery, SortDirection } from './api.models';
import { Person, Priority } from './projects.models';

export type TaskStatus = 'todo' | 'in_progress' | 'in_review' | 'done';

/** The values of the lists, in the order of the work (Go: domain/enums.go). */
export const TASK_STATUSES: readonly TaskStatus[] = ['todo', 'in_progress', 'in_review', 'done'];

/** A task, in a list and on its own page (Go: dto.TaskResponse). Dates look like 2026-12-31. */
export interface Task {
  id: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: Priority;
  dueDate: string | null;
  /** The due date has passed and the task is not done. The server decides. */
  overdue: boolean;
  project: { id: string; name: string };
  assignee: Person | null;
  createdBy: Person;
  completedAt: string | null;
  createdAt: string;
  /** What the user may do with this task. The server checks again for every action. */
  access: { edit: boolean; delete: boolean; changeStatus: boolean };
}

export interface TaskQuery extends PageQuery {
  search: string;
  status: '' | TaskStatus;
  priority: '' | Priority;
  /** Empty means all projects. */
  projectId: string;
  /** Only the tasks assigned to the user who asks ("My Tasks"). */
  mine: boolean;
  overdue: boolean;
  sort: 'title' | 'status' | 'priority' | 'dueDate' | 'createdAt';
  direction: SortDirection;
}

/** What the task form sends (Go: dto.CreateTaskRequest and dto.UpdateTaskRequest). */
export interface TaskInput {
  title: string;
  description: string;
  status: TaskStatus;
  priority: Priority;
  /** Empty means no due date. */
  dueDate: string;
  /** Empty means nobody. */
  assigneeId: string;
}
