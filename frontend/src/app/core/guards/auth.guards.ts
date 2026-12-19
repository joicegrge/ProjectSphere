import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { map } from 'rxjs';

import { Role, User } from '../models/auth.models';
import { AuthService } from '../services/auth.service';

// Guards decide which pages open. They are for convenience only: the real
// protection is in the backend, which checks every request again.

/** The first page of each role. */
export function homePath(user: User): string {
  return user.role === 'super_admin' ? '/platform' : '/workspace';
}

/** Opens a page only for the given roles. Others go to their own home page. */
export function allowRoles(roles: readonly Role[]): CanActivateFn {
  return () => {
    const router = inject(Router);
    return inject(AuthService)
      .loadUser()
      .pipe(
        map((user) => {
          if (!user) {
            return router.parseUrl('/login');
          }
          return roles.includes(user.role) || router.parseUrl(homePath(user));
        }),
      );
  };
}

/** Shows the login page only to visitors who are not logged in. */
export const guestGuard: CanActivateFn = () => {
  const router = inject(Router);
  return inject(AuthService)
    .loadUser()
    .pipe(map((user) => (user ? router.parseUrl(homePath(user)) : true)));
};
