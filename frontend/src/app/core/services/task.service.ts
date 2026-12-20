import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import { Page } from '../models/api.models';
import { Task, TaskInput, TaskQuery, TaskStatus } from '../models/tasks.models';

/** Tasks of the logged-in user's organization. */
@Injectable({ providedIn: 'root' })
export class TaskService {
  private readonly http = inject(HttpClient);
  private readonly base = '/api/v1/tasks';

  /** The backend returns only the tasks of projects that this user may see. */
  list(query: TaskQuery): Observable<Page<Task>> {
    return this.http.get<Page<Task>>(this.base, { params: toParams(query) });
  }

  get(id: string): Observable<Task> {
    return this.http.get<Task>(`${this.base}/${id}`);
  }

  create(projectId: string, input: TaskInput): Observable<Task> {
    return this.http.post<Task>(this.base, { projectId, ...input });
  }

  /** A task never changes its project, so there is no project in the request. */
  update(id: string, input: TaskInput): Observable<Task> {
    return this.http.put<Task>(`${this.base}/${id}`, input);
  }

  /** The person the task is assigned to may always do this. */
  setStatus(id: string, status: TaskStatus): Observable<Task> {
    return this.http.patch<Task>(`${this.base}/${id}/status`, { status });
  }

  delete(id: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/${id}`);
  }
}
