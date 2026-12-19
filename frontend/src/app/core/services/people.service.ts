import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import { Role } from '../models/auth.models';
import { Person } from '../models/projects.models';

/** The active people of the organization, for choosing a manager, member or assignee. */
@Injectable({ providedIn: 'root' })
export class PeopleService {
  private readonly http = inject(HttpClient);

  /** Every member of the organization may ask. It returns names and roles only. */
  list(search = '', role: '' | Exclude<Role, 'super_admin'> = ''): Observable<Person[]> {
    return this.http.get<Person[]>('/api/v1/people', { params: toParams({ search, role }) });
  }
}
