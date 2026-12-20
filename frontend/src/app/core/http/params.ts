import { HttpParams } from '@angular/common/http';

/** Turns a query object into URL parameters. Empty values and switched-off flags are left out. */
export function toParams(query: object): HttpParams {
  let params = new HttpParams();
  for (const [key, value] of Object.entries(query)) {
    if (value !== '' && value !== null && value !== undefined && value !== false) {
      params = params.set(key, String(value));
    }
  }
  return params;
}
