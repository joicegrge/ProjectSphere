import { PageQuery, SortDirection } from './api.models';
import { Role } from './auth.models';

export type ProjectStatus = 'planning' | 'active' | 'on_hold' | 'completed' | 'cancelled';
export type Priority = 'low' | 'medium' | 'high' | 'urgent';

/** The values of the lists, in the order that people expect (Go: domain/enums.go). */
export const PROJECT_STATUSES: readonly ProjectStatus[] = [
  'planning',
  'active',
  'on_hold',
  'completed',
  'cancelled',
];
export const PRIORITIES: readonly Priority[] = ['low', 'medium', 'high', 'urgent'];

/** A person of the organization, as much as a picker needs (Go: dto.PersonResponse). */
export interface Person {
  id: string;
  fullName: string;
  role: Role;
  jobTitle: string;
}

/** A project in a list (Go: dto.ProjectResponse). Dates look like 2026-12-31. */
export interface Project {
  id: string;
  name: string;
  description: string;
  status: ProjectStatus;
  priority: Priority;
  startDate: string;
  endDate: string | null;
  manager: Person;
  /** The people who joined. The manager is not counted. */
  memberCount: number;
  taskCount: number;
  doneCount: number;
  createdAt: string;
}

/** One project with its members, and what the user may do with it. */
export interface ProjectDetail extends Project {
  members: Person[];
  access: { edit: boolean; delete: boolean; manageMembers: boolean };
}

export interface ProjectQuery extends PageQuery {
  search: string;
  status: '' | ProjectStatus;
  priority: '' | Priority;
  sort: 'name' | 'status' | 'priority' | 'startDate' | 'endDate' | 'createdAt';
  direction: SortDirection;
}

/** What the project form sends (Go: dto.ProjectRequest). */
export interface ProjectInput {
  name: string;
  description: string;
  status: ProjectStatus;
  priority: Priority;
  startDate: string;
  /** Empty means no end date. */
  endDate: string;
  /** Empty means "keep it" when editing, and "me" when creating. */
  managerId: string;
}
