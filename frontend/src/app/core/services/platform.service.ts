import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { TenantTotals } from '../models/api.models';

/** Organization data for the Super Admin. */
@Injectable({ providedIn: 'root' })
export class PlatformService {
  private readonly http = inject(HttpClient);

  /** Number of organizations, by status. */
  getTenantTotals(): Observable<TenantTotals> {
    return this.http.get<TenantTotals>('/api/v1/platform/tenants/totals');
  }
}
