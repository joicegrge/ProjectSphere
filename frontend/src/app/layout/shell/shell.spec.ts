import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { User } from '../../core/models/auth.models';
import { SessionService } from '../../core/services/session.service';
import { Shell } from './shell';

describe('Shell', () => {
  let fixture: ComponentFixture<Shell>;
  let page: HTMLElement;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()],
    });
    TestBed.inject(SessionService).start(
      'token',
      {
        fullName: 'Priya Nair',
        role: 'team_member',
        permissions: [] as string[],
        organization: { id: '1', name: 'Acme Technologies', code: 'acme' },
      } as User,
      false,
    );
    fixture = TestBed.createComponent(Shell);
    page = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  it('shows the user, the role and the organization', () => {
    const header = page.querySelector('.topbar')!.textContent;
    expect(header).toContain('Acme Technologies');
    expect(header).toContain('Priya Nair');
    expect(header).toContain('Team Member');
    expect(page.querySelector('.avatar')!.textContent).toBe('PN');
  });

  it('opens the menu and closes it with Escape', () => {
    const isOpen = () => page.querySelector('.shell--menu-open') !== null;

    page.querySelector<HTMLElement>('.topbar__menu')!.click();
    fixture.detectChanges();
    expect(isOpen()).toBe(true);

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    fixture.detectChanges();
    expect(isOpen()).toBe(false);
  });

  it('signs out even when the server does not answer', () => {
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    page.querySelector<HTMLElement>('.sidebar__signout')!.click();
    TestBed.inject(HttpTestingController)
      .expectOne('/api/v1/auth/logout')
      .error(new ProgressEvent('error'));

    expect(TestBed.inject(SessionService).token).toBeNull();
    expect(navigate).toHaveBeenCalledWith('/login');
  });
});
