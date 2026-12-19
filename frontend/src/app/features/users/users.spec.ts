import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Page } from '../../core/models/api.models';
import { User } from '../../core/models/auth.models';
import { AdminUser } from '../../core/models/users.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { Users } from './users';

const USERS_URL = '/api/v1/users';

const person = (overrides: Partial<AdminUser>): AdminUser => ({
  id: 'x',
  fullName: 'Someone',
  email: 'someone@acme.test',
  role: 'team_member',
  status: 'active',
  jobTitle: '',
  phone: '',
  lastLoginAt: null,
  createdAt: '2026-12-19T10:00:00Z',
  ...overrides,
});
const anita = person({ id: 'me', fullName: 'Anita', email: 'anita@acme.test', role: 'org_admin' });
const priya = person({ id: 'priya-id', fullName: 'Priya', email: 'priya@acme.test' });

const page = (...items: AdminUser[]): Page<AdminUser> => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 10,
});

describe('Users', () => {
  let fixture: ComponentFixture<Users>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const listRequest = () => http.expectOne((r) => r.url === USERS_URL && r.method === 'GET');
  const rowButtons = (row: number) =>
    [...element.querySelectorAll('tbody tr')[row].querySelectorAll('button')].map((b) =>
      b.textContent?.trim(),
    );
  const type = (id: string, value: string) => {
    const field = element.querySelector<HTMLInputElement | HTMLSelectElement>(`#${id}`)!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    field.dispatchEvent(new Event('change'));
  };
  const press = (selector: string, text: string) => {
    [...element.querySelectorAll<HTMLButtonElement>(selector)]
      .find((b) => b.textContent?.trim() === text)!
      .click();
    fixture.detectChanges();
  };
  /** Renders again until the dialog has opened, which takes a few rounds. */
  const settle = async () => {
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
  };

  beforeEach(() => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    TestBed.inject(SessionService).start('token', { id: 'me', role: 'org_admin' } as User, false);
    fixture = TestBed.createComponent(Users);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  it('shows the users and marks the administrator', () => {
    listRequest().flush(page(anita, priya));
    fixture.detectChanges();

    expect(element.querySelector('tbody')!.textContent).toContain('Priya');
    expect(element.querySelectorAll('tbody tr')[0].textContent).toContain('(you)');
  });

  it('does not offer the administrator dangerous actions on themself', () => {
    listRequest().flush(page(anita, priya));
    fixture.detectChanges();

    expect(rowButtons(0)).toEqual(['Edit']);
    expect(rowButtons(1)).toEqual(['Edit', 'Reset password', 'Deactivate']);
  });

  it('adds a user, and sends no organization with the request', async () => {
    listRequest().flush(page(anita));
    fixture.detectChanges();

    press('button', 'Add user');
    await settle();
    type('user-name', ' Nina New ');
    type('user-email', 'nina@acme.test');
    type('user-role', 'project_manager');
    type('user-password', 'Temp-Pass-1');
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();

    const request = http.expectOne((r) => r.url === USERS_URL && r.method === 'POST');
    expect(request.request.body).toEqual({
      fullName: 'Nina New',
      email: 'nina@acme.test',
      role: 'project_manager',
      jobTitle: '',
      phone: '',
      password: 'Temp-Pass-1',
    });
    request.flush(person({ id: 'n', fullName: 'Nina New' }), {
      status: 201,
      statusText: 'Created',
    });

    listRequest().flush(page(anita)); // the list is loaded again
  });

  it('shows "email already used" next to the email field', async () => {
    listRequest().flush(page(anita));
    fixture.detectChanges();
    press('button', 'Add user');
    await settle();
    type('user-name', 'Nina');
    type('user-email', 'priya@acme.test');
    type('user-password', 'Temp-Pass-1');
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();

    http
      .expectOne((r) => r.url === USERS_URL && r.method === 'POST')
      .flush(
        {
          error: {
            code: 'conflict',
            message: 'Please check the highlighted fields.',
            requestId: '1',
            fields: { email: 'This email already has an account.' },
          },
        },
        { status: 409, statusText: 'Conflict' },
      );
    fixture.detectChanges();

    expect(element.querySelector('#user-email-error')?.textContent).toContain(
      'already has an account',
    );
    expect(element.querySelector('dialog[open]')).not.toBeNull(); // the dialog stays open
  });

  it('does not let the administrator change their own role', async () => {
    listRequest().flush(page(anita, priya));
    fixture.detectChanges();

    press('tbody tr:first-child button', 'Edit');
    await settle();
    expect(element.querySelector<HTMLSelectElement>('#user-role')!.disabled).toBe(true);
    expect(element.querySelector('#user-password')).toBeNull(); // editing never sets a password
    expect(element.querySelector('dialog[open]')!.textContent).toContain(
      'cannot change your own role',
    );
  });

  it('asks before deactivating, then changes only that user', () => {
    listRequest().flush(page(anita, priya));
    fixture.detectChanges();

    press('tbody tr:nth-child(2) button', 'Deactivate');
    http.expectNone(`${USERS_URL}/priya-id/status`); // only the question so far
    expect(element.querySelector('dialog[open]')!.textContent).toContain('signed out at once');

    element.querySelector<HTMLButtonElement>('dialog[open] .button--danger')!.click();
    const change = http.expectOne(`${USERS_URL}/priya-id/status`);
    expect(change.request.method).toBe('PATCH');
    expect(change.request.body).toEqual({ status: 'inactive' });
    change.flush({ ...priya, status: 'inactive' });

    listRequest().flush(page(anita, { ...priya, status: 'inactive' }));
    fixture.detectChanges();
    expect(rowButtons(1)).toContain('Activate');
  });
});
