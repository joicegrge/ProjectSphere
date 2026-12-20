import { Project } from './projects.models';
import { Task } from './tasks.models';

// Alerts and the audit log (Go: dto/notifications.go).

export interface AppNotification {
  id: string;
  type: string;
  title: string;
  message: string;
  /** What the alert is about, such as "task" or "project". */
  entityType: string;
  entityId: string | null;
  read: boolean;
  createdAt: string;
}

export interface NotificationQuery {
  page: number;
  pageSize: number;
  unread: boolean;
}

export type AuditCategory =
  | ''
  | 'sign_ins'
  | 'users'
  | 'projects'
  | 'tasks'
  | 'comments'
  | 'files'
  | 'settings'
  | 'permissions';

export interface AuditEntry {
  id: string;
  /** For example "task.created". */
  action: string;
  actor: string;
  entityType: string;
  entityId: string | null;
  details: Record<string, unknown> | null;
  ipAddress: string;
  createdAt: string;
}

export interface AuditQuery {
  page: number;
  pageSize: number;
  category: AuditCategory;
}

/** The start page numbers (Go: dto.DashboardResponse). */
export interface Dashboard {
  /** Every status is present, also with 0. */
  projectsByStatus: Record<string, number>;
  tasksByStatus: Record<string, number>;
  myTasksByStatus: Record<string, number>;
  overdueTotal: number;
  overdueTasks: Task[];
  activeProjects: Project[];
  /** Null when the user may not read the audit log. */
  recentActivity: AuditEntry[] | null;
}
