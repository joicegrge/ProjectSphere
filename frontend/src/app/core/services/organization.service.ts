import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { Organization } from '../models/api.models';
import { OrganizationUpdate } from '../models/users.models';

/** The organization of the logged-in user. */
@Injectable({ providedIn: 'root' })
export class OrganizationService {
  private readonly http = inject(HttpClient);

  /** There is no ID: the backend knows the organization from the token. */
  getCurrent(): Observable<Organization> {
    return this.http.get<Organization>('/api/v1/organization');
  }

  /** Only the Organization Admin may do this. The code is not part of the request. */
  update(update: OrganizationUpdate): Observable<Organization> {
    return this.http.put<Organization>('/api/v1/organization', update);
  }
}
