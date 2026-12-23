import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, tap } from 'rxjs';

import { User } from '../models/auth.models';
import { OwnProfileUpdate } from '../models/users.models';
import { SessionService } from './session.service';

/** The logged-in user's own details and password. It works for every role. */
@Injectable({ providedIn: 'root' })
export class AccountService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly session = inject(SessionService);

  /** Saves the details, and shows them everywhere at once, for example in the header. */
  updateProfile(update: OwnProfileUpdate): Observable<User> {
    return this.http
      .put<User>('/api/v1/auth/me', update)
      .pipe(tap((user) => this.session.setUser(user)));
  }

  /** For administrators. The code is shown once and cannot be asked for again. */
  createRecoveryCode(currentPassword: string): Observable<{ code: string }> {
    return this.http.post<{ code: string }>('/api/v1/auth/recovery-code', { currentPassword });
  }

  /** Two-factor sign-in: get the key for the authenticator app. */
  setupTwoFactor(currentPassword: string): Observable<{ secret: string; uri: string }> {
    return this.http.post<{ secret: string; uri: string }>('/api/v1/auth/2fa/setup', {
      currentPassword,
    });
  }

  /** Switching it on or off ends every session, so the user signs in again. */
  enableTwoFactor(code: string): Observable<void> {
    return this.signInAgain(
      this.http.post<void>('/api/v1/auth/2fa/enable', { code }),
      'Two-factor sign-in is on. Please sign in with your code.',
    );
  }

  disableTwoFactor(currentPassword: string, code: string): Observable<void> {
    return this.signInAgain(
      this.http.post<void>('/api/v1/auth/2fa/disable', { currentPassword, code }),
      'Two-factor sign-in is off. Please sign in again.',
    );
  }

  private signInAgain(request: Observable<void>, notice: string): Observable<void> {
    return request.pipe(
      tap(() => {
        this.session.end(notice);
        void this.router.navigateByUrl('/login');
      }),
    );
  }

  /**
   * Replaces the password. The server ends every session, including this one, so the
   * browser forgets it too and the user signs in again with the new password.
   */
  changePassword(currentPassword: string, newPassword: string): Observable<void> {
    return this.http
      .post<void>('/api/v1/auth/change-password', { currentPassword, newPassword })
      .pipe(
        tap(() => {
          this.session.end('Your password was changed. Please sign in again.');
          void this.router.navigateByUrl('/login');
        }),
      );
  }
}
