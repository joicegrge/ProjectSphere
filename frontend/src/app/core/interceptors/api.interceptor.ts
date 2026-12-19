import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';

import { ApiError, ApiErrorResponse } from '../models/api.models';
import { SessionService } from '../services/session.service';

/**
 * Runs around every request to our API. It
 * 1. adds the JWT,
 * 2. turns every failure into an ApiError with a readable message,
 * 3. returns to the login page when the session has ended.
 */
export const apiInterceptor: HttpInterceptorFn = (request, next) => {
  // Never send the token to another website.
  if (!request.url.startsWith('/api/')) {
    return next(request);
  }

  const session = inject(SessionService);
  const router = inject(Router);

  const token = session.token;
  const outgoing = token
    ? request.clone({ setHeaders: { Authorization: `Bearer ${token}` } })
    : request;

  return next(outgoing).pipe(
    catchError((response: HttpErrorResponse) => {
      const error = toApiError(response);
      // Only when this token is still in use. A late answer to an old request
      // must not end a new session.
      if (error.status === 401 && token && token === session.token) {
        session.end(error.message);
        void router.navigateByUrl('/login');
      }
      return throwError(() => error);
    }),
  );
};

/** Uses the message from our API, or a general one if the API did not answer. */
function toApiError(response: HttpErrorResponse): ApiError {
  const body = (response.error as ApiErrorResponse | null)?.error;
  if (body?.code) {
    return new ApiError(response.status, body.code, body.message, body.fields);
  }
  return new ApiError(
    response.status,
    'unreachable',
    'The server cannot be reached. Check your connection and try again.',
  );
}
