import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import {
  AccountStatus,
  ActivityEntry,
  ActivityQuery,
  Page,
  PlatformSettings,
  RegisterTenantRequest,
  Tenant,
  TenantAdmin,
  TenantQuery,
  TenantTotals,
} from '../models/api.models';

/** Everything the Super Admin does with the platform. */
@Injectable({ providedIn: 'root' })
export class PlatformService {
  private readonly http = inject(HttpClient);
  private readonly base = '/api/v1/platform';

  getTenantTotals(): Observable<TenantTotals> {
    return this.http.get<TenantTotals>(`${this.base}/tenants/totals`);
  }

  listTenants(query: TenantQuery): Observable<Page<Tenant>> {
    return this.http.get<Page<Tenant>>(`${this.base}/tenants`, { params: toParams(query) });
  }

  registerTenant(request: RegisterTenantRequest): Observable<Tenant> {
    return this.http.post<Tenant>(`${this.base}/tenants`, request);
  }

  setTenantStatus(id: string, status: AccountStatus): Observable<Tenant> {
    return this.http.patch<Tenant>(`${this.base}/tenants/${id}/status`, { status });
  }

  listAdmins(tenantId: string): Observable<TenantAdmin[]> {
    return this.http.get<TenantAdmin[]>(`${this.base}/tenants/${tenantId}/admins`);
  }

  resetAdminPassword(tenantId: string, adminId: string, password: string): Observable<void> {
    return this.http.post<void>(`${this.base}/tenants/${tenantId}/admins/${adminId}/password`, {
      password,
    });
  }

  getSettings(): Observable<PlatformSettings> {
    return this.http.get<PlatformSettings>(`${this.base}/settings`);
  }

  updateSettings(settings: PlatformSettings): Observable<PlatformSettings> {
    return this.http.put<PlatformSettings>(`${this.base}/settings`, settings);
  }

  listActivity(query: ActivityQuery): Observable<Page<ActivityEntry>> {
    return this.http.get<Page<ActivityEntry>>(`${this.base}/activity`, {
      params: toParams(query),
    });
  }
}
