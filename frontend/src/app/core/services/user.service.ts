import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import { AccountStatus, Page } from '../models/api.models';
import { AdminUser, NewUserInput, UserInput, UserQuery } from '../models/users.models';

/** The user management of an Organization Admin. */
@Injectable({ providedIn: 'root' })
export class UserService {
  private readonly http = inject(HttpClient);
  private readonly base = '/api/v1/users';

  list(query: UserQuery): Observable<Page<AdminUser>> {
    return this.http.get<Page<AdminUser>>(this.base, { params: toParams(query) });
  }

  /** There is no organization in the request: the backend uses the admin's own. */
  create(input: NewUserInput): Observable<AdminUser> {
    return this.http.post<AdminUser>(this.base, input);
  }

  update(id: string, input: UserInput): Observable<AdminUser> {
    return this.http.put<AdminUser>(`${this.base}/${id}`, input);
  }

  setStatus(id: string, status: AccountStatus): Observable<AdminUser> {
    return this.http.patch<AdminUser>(`${this.base}/${id}/status`, { status });
  }

  resetPassword(id: string, password: string): Observable<void> {
    return this.http.post<void>(`${this.base}/${id}/password`, { password });
  }
}
