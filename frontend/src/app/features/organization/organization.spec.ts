import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Organization } from '../../core/models/api.models';
import { User } from '../../core/models/auth.models';
import { SessionService } from '../../core/services/session.service';
import { OrganizationPage } from './organization';

const URL = '/api/v1/organization';

const acme: Organization = {
  id: 'o',
  name: 'Acme',
  code: 'acme',
  contactName: 'Anita',
  contactEmail: 'anita@acme.test',
  contactPhone: '',
  address: '',
  website: '',
};

describe('OrganizationPage', () => {
  let fixture: ComponentFixture<OrganizationPage>;
  let element: HTMLElement;
  let http: HttpTestingController;
  let session: SessionService;

  const type = (id: string, value: string) => {
    const input = element.querySelector<HTMLInputElement>(`#${id}`)!;
    input.value = value;
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges(); // buttons that depend on the form are updated now
  };
  const save = () => {
    element.querySelector<HTMLButtonElement>('button[type=submit]')!.click();
    fixture.detectChanges();
  };

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    session = TestBed.inject(SessionService);
    session.start(
      'token',
      {
        id: 'me',
        role: 'org_admin',
        organization: { id: 'o', name: 'Acme', code: 'acme' },
      } as User,
      false,
    );
    fixture = TestBed.createComponent(OrganizationPage);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();

    http.expectOne(URL).flush(acme);
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  it('shows the profile, and the code that cannot be changed', () => {
    expect(element.querySelector<HTMLInputElement>('#org-name')!.value).toBe('Acme');
    expect(element.textContent).toContain('cannot be changed');
    expect(element.querySelector('#org-code')).toBeNull(); // there is no field for it
    expect(element.querySelector<HTMLButtonElement>('button[type=submit]')!.disabled).toBe(true);
  });

  it('does not send a website that is not a web address', () => {
    type('org-website', 'not a web address');
    save();

    expect(element.textContent).toContain('Enter a full web address');
    http.expectNone(URL);
  });

  it('saves the trimmed details and updates the name in the header', () => {
    type('org-name', '  Acme Ltd  ');
    type('org-website', 'https://acme.example');
    save();

    const request = http.expectOne(URL);
    expect(request.request.method).toBe('PUT');
    expect(request.request.body).toEqual({
      name: 'Acme Ltd',
      contactName: 'Anita',
      contactEmail: 'anita@acme.test',
      contactPhone: '',
      address: '',
      website: 'https://acme.example',
    });
    request.flush({ ...acme, name: 'Acme Ltd', website: 'https://acme.example' });

    expect(session.user()?.organization?.name).toBe('Acme Ltd');
  });
});
