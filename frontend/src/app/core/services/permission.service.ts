import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { PermissionsView } from '../models/users.models';

/** What the roles of the organization may do. Only for the Organization Admin. */
@Injectable({ providedIn: 'root' })
export class PermissionService {
  private readonly http = inject(HttpClient);

  get(): Observable<PermissionsView> {
    return this.http.get<PermissionsView>('/api/v1/permissions');
  }

  /** Gives the role exactly these permissions. */
  set(role: string, permissions: string[]): Observable<string[]> {
    return this.http.put<string[]>(`/api/v1/permissions/${role}`, { permissions });
  }
}
