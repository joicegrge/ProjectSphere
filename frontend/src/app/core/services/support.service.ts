import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import { Page, PageQuery, SupportGrant, SupportView } from '../models/api.models';

/**
 * Support access has two sides. The Super Admin asks (the "platform" methods), and
 * the Organization Admin decides (the "organization" methods).
 */
@Injectable({ providedIn: 'root' })
export class SupportService {
  private readonly http = inject(HttpClient);

  // --- Super Admin ---

  listOwn(query: PageQuery): Observable<Page<SupportGrant>> {
    return this.http.get<Page<SupportGrant>>('/api/v1/platform/support-access', {
      params: toParams(query),
    });
  }

  request(organizationId: string, reason: string): Observable<void> {
    return this.http.post<void>('/api/v1/platform/support-access', { organizationId, reason });
  }

  end(id: string): Observable<void> {
    return this.http.post<void>(`/api/v1/platform/support-access/${id}/end`, null);
  }

  view(id: string): Observable<SupportView> {
    return this.http.get<SupportView>(`/api/v1/platform/support-access/${id}/workspace`);
  }

  // --- Organization Admin ---

  listReceived(query: PageQuery): Observable<Page<SupportGrant>> {
    return this.http.get<Page<SupportGrant>>('/api/v1/support-access', {
      params: toParams(query),
    });
  }

  approve(id: string, hours: number): Observable<void> {
    return this.http.post<void>(`/api/v1/support-access/${id}/approve`, { hours });
  }

  reject(id: string): Observable<void> {
    return this.http.post<void>(`/api/v1/support-access/${id}/reject`, null);
  }

  revoke(id: string): Observable<void> {
    return this.http.post<void>(`/api/v1/support-access/${id}/revoke`, null);
  }
}
