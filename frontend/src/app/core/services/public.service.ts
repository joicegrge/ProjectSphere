import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { PublicInfo } from '../models/api.models';

/** Information that the login page can read before anybody has signed in. */
@Injectable({ providedIn: 'root' })
export class PublicService {
  private readonly http = inject(HttpClient);

  getInfo(): Observable<PublicInfo> {
    return this.http.get<PublicInfo>('/api/v1/public/info');
  }
}
