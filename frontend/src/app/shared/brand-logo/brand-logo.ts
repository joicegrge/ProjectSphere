import { Component } from '@angular/core';

/**
 * The ProjectSphere word mark. It uses the text colour of its surroundings, so it
 * works on navy and on white backgrounds.
 */
@Component({
  selector: 'app-brand-logo',
  template: `<span class="logo" role="img" aria-label="ProjectSphere"
    ><span aria-hidden="true">PROJECT<span class="logo__accent">SPHERE</span></span></span
  >`,
  styles: `
    .logo {
      font-family: Michroma, Poppins, sans-serif;
      -webkit-text-stroke: 0.04em currentcolor; /* the font has no bold version */
      font-size: var(--logo-size, 1.25rem);
      line-height: 1;
      white-space: nowrap;
    }

    .logo__accent {
      color: var(--logo-accent, var(--color-accent));
    }
  `,
})
export class BrandLogo {}
