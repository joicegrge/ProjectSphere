import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';

import { Role, TENANT_ROLES, User } from '../models/auth.models';
import { SessionService } from '../services/session.service';
import { allowRoles, guestGuard } from './auth.guards';

@Component({ template: '' })
class EmptyPage {}

describe('route guards', () => {
  beforeEach(() => {
    sessionStorage.clear();
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([
          { path: 'login', component: EmptyPage, canActivate: [guestGuard] },
          { path: 'platform', component: EmptyPage, canActivate: [allowRoles(['super_admin'])] },
          { path: 'workspace', component: EmptyPage, canActivate: [allowRoles(TENANT_ROLES)] },
        ]),
      ],
    });
  });

  /** Opens a page as the given role and returns where the user really arrives. */
  async function open(url: string, role: Role | null): Promise<string> {
    if (role) {
      TestBed.inject(SessionService).start('token', { role } as User, false);
    }
    await RouterTestingHarness.create(url);
    return TestBed.inject(Router).url;
  }

  const cases: [Role | null, string, string][] = [
    // role, page they ask for, page they get
    [null, '/platform', '/login'],
    [null, '/workspace', '/login'],
    [null, '/login', '/login'],
    ['super_admin', '/platform', '/platform'],
    ['super_admin', '/workspace', '/platform'],
    ['super_admin', '/login', '/platform'],
    ['org_admin', '/workspace', '/workspace'],
    ['org_admin', '/platform', '/workspace'],
    ['project_manager', '/platform', '/workspace'],
    ['team_member', '/platform', '/workspace'],
    ['team_member', '/login', '/workspace'],
  ];

  for (const [role, asked, expected] of cases) {
    it(`${role ?? 'a visitor'} asking for ${asked} gets ${expected}`, async () => {
      expect(await open(asked, role)).toBe(expected);
    });
  }
});
