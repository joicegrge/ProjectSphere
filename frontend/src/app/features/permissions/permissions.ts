import { Component, computed, inject, signal } from '@angular/core';
import { forkJoin } from 'rxjs';

import { ApiError } from '../../core/models/api.models';
import { ROLE_LABELS } from '../../core/models/auth.models';
import { PermissionService } from '../../core/services/permission.service';
import { PageHeader } from '../../shared/page-header/page-header';
import { ToastService } from '../../shared/toast/toast.service';
import { labelOf } from './permission-labels';

/** The roles whose permissions can be changed, in the order of the columns. */
const CONFIGURABLE_ROLES = ['project_manager', 'team_member'] as const;

/** Choose what the Project Manager and the Team Member of the organization may do. */
@Component({
  selector: 'app-permissions',
  imports: [PageHeader],
  templateUrl: './permissions.html',
  styleUrl: './permissions.scss',
})
export class Permissions {
  private readonly service = inject(PermissionService);
  private readonly toast = inject(ToastService);

  protected readonly roles = CONFIGURABLE_ROLES.map((key) => ({ key, label: ROLE_LABELS[key] }));
  protected readonly loading = signal(true);
  protected readonly loadError = signal('');
  protected readonly saving = signal(false);

  private readonly available = signal<string[]>([]);
  /** What the server has. */
  private readonly saved = signal<Record<string, string[]>>({});
  /** What the checkboxes show. */
  private readonly chosen = signal<Record<string, string[]>>({});

  /** The permissions in groups, for the table. */
  protected readonly groups = computed(() => {
    const byGroup = new Map<string, { key: string; label: string; hint: string }[]>();
    for (const key of this.available()) {
      const { group, label, hint } = labelOf(key);
      byGroup.set(group, [...(byGroup.get(group) ?? []), { key, label, hint }]);
    }
    return [...byGroup].map(([name, permissions]) => ({ name, permissions }));
  });

  /** The roles whose checkboxes differ from what is saved. */
  private readonly changedRoles = computed(() =>
    CONFIGURABLE_ROLES.filter((role) => !sameSet(this.saved()[role], this.chosen()[role])),
  );
  protected readonly dirty = computed(() => this.changedRoles().length > 0);

  constructor() {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.loadError.set('');
    this.service.get().subscribe({
      next: (view) => {
        this.available.set(view.available);
        this.saved.set(view.roles);
        this.chosen.set(structuredClone(view.roles));
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.loadError.set(error.message);
        this.loading.set(false);
      },
    });
  }

  protected isAllowed(role: string, key: string): boolean {
    return this.chosen()[role]?.includes(key) ?? false;
  }

  protected toggle(role: string, key: string, allowed: boolean): void {
    this.chosen.update((current) => {
      const others = (current[role] ?? []).filter((existing) => existing !== key);
      return { ...current, [role]: allowed ? [...others, key] : others };
    });
  }

  protected discard(): void {
    this.chosen.set(structuredClone(this.saved()));
  }

  /** Saves only the roles that were changed. */
  protected save(): void {
    if (this.saving() || !this.dirty()) {
      return;
    }
    this.saving.set(true);

    const requests = Object.fromEntries(
      this.changedRoles().map((role) => [role, this.service.set(role, this.chosen()[role])]),
    );
    forkJoin(requests).subscribe({
      next: (results) => {
        this.saved.update((current) => ({ ...current, ...results }));
        this.chosen.set(structuredClone(this.saved()));
        this.saving.set(false);
        this.toast.success('Permissions saved.');
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.toast.error(error.message);
        this.load(); // show what the server really has
      },
    });
  }
}

/** True when both lists hold the same permissions, whatever their order. */
function sameSet(a: string[] = [], b: string[] = []): boolean {
  return a.length === b.length && a.every((item) => b.includes(item));
}
