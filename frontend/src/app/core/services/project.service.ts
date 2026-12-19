import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import { Page } from '../models/api.models';
import { ProjectDetail, ProjectInput, ProjectQuery, Project } from '../models/projects.models';

/** Projects of the logged-in user's organization. */
@Injectable({ providedIn: 'root' })
export class ProjectService {
  private readonly http = inject(HttpClient);
  private readonly base = '/api/v1/projects';

  /** The backend returns only the projects that this user may see. */
  list(query: ProjectQuery): Observable<Page<Project>> {
    return this.http.get<Page<Project>>(this.base, { params: toParams(query) });
  }

  get(id: string): Observable<ProjectDetail> {
    return this.http.get<ProjectDetail>(`${this.base}/${id}`);
  }

  create(input: ProjectInput): Observable<ProjectDetail> {
    return this.http.post<ProjectDetail>(this.base, input);
  }

  update(id: string, input: ProjectInput): Observable<ProjectDetail> {
    return this.http.put<ProjectDetail>(`${this.base}/${id}`, input);
  }

  delete(id: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/${id}`);
  }

  addMember(projectId: string, userId: string): Observable<void> {
    return this.http.post<void>(`${this.base}/${projectId}/members`, { userId });
  }

  removeMember(projectId: string, userId: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/${projectId}/members/${userId}`);
  }
}
