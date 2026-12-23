import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, catchError, finalize, map, of, tap } from 'rxjs';

import { LoginRequest, LoginResponse, User } from '../models/auth.models';
import { SessionService } from './session.service';

/** Login, logout and loading the current user. */
@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly session = inject(SessionService);

  login(request: LoginRequest): Observable<User> {
    this.session.end(); // an old token must not be sent with the login
    return this.http.post<LoginResponse>('/api/v1/auth/login', request).pipe(
      tap((response) => this.session.start(response.token, response.user, request.rememberMe)),
      map((response) => response.user),
    );
  }

  /** Sets a new password with a recovery code, for somebody who cannot sign in. */
  recover(email: string, code: string, newPassword: string): Observable<void> {
    return this.http.post<void>('/api/v1/auth/recover', { email, code, newPassword });
  }

  /** Ends the session on the server. The browser forgets it even if that fails. */
  logout(): void {
    this.http
      .post('/api/v1/auth/logout', null)
      .pipe(
        catchError(() => of(null)),
        finalize(() => {
          this.session.end();
          void this.router.navigateByUrl('/login');
        }),
      )
      .subscribe();
  }

  /**
   * Returns the user, loading it when only the token is known. This happens after
   * the page is refreshed, because signals are cleared but the token is stored.
   */
  loadUser(): Observable<User | null> {
    const user = this.session.user();
    if (user) {
      return of(user);
    }
    if (!this.session.token) {
      return of(null);
    }
    return this.http.get<User>('/api/v1/auth/me').pipe(
      tap((loaded) => this.session.setUser(loaded)),
      catchError(() => of(null)),
    );
  }
}
