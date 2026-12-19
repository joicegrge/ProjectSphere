import { Injectable, signal } from '@angular/core';

import { User } from '../models/auth.models';

const TOKEN_KEY = 'projectsphere.token';

/**
 * Remembers who is logged in. It makes no HTTP calls, so the interceptor can use it.
 *
 * Changing these values in the browser gives nobody more rights: the server checks
 * the token and the role again on every request.
 */
@Injectable({ providedIn: 'root' })
export class SessionService {
  private readonly currentUser = signal<User | null>(null);

  /** The logged-in user, or null. */
  readonly user = this.currentUser.asReadonly();

  /** Message for the login page, for example after the session has ended. */
  readonly notice = signal('');

  /**
   * Whether the user has the permission, from the list that arrived at sign-in. It only
   * decides which buttons to offer. The backend checks again with every request.
   */
  can(permission: string): boolean {
    return this.currentUser()?.permissions.includes(permission) ?? false;
  }

  get token(): string | null {
    return sessionStorage.getItem(TOKEN_KEY) ?? localStorage.getItem(TOKEN_KEY);
  }

  /**
   * Starts a session. "Remember me" uses localStorage, which survives closing the
   * browser. Otherwise sessionStorage forgets the token when the tab is closed.
   */
  start(token: string, user: User, rememberMe: boolean): void {
    this.end();
    (rememberMe ? localStorage : sessionStorage).setItem(TOKEN_KEY, token);
    this.currentUser.set(user);
  }

  /** Stores the user that was loaded with an existing token. */
  setUser(user: User): void {
    this.currentUser.set(user);
  }

  /** Forgets the token and the user, and optionally tells the login page why. */
  end(notice = ''): void {
    sessionStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(TOKEN_KEY);
    this.currentUser.set(null);
    this.notice.set(notice);
  }
}
