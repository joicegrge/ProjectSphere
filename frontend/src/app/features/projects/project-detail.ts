import { DatePipe } from '@angular/common';
import { Component, OnInit, computed, inject, input, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';

import { ApiError } from '../../core/models/api.models';
import { ROLE_LABELS } from '../../core/models/auth.models';
import { Person, ProjectDetail } from '../../core/models/projects.models';
import { PeopleService } from '../../core/services/people.service';
import { ProjectService } from '../../core/services/project.service';
import { SessionService } from '../../core/services/session.service';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { PageHeader } from '../../shared/page-header/page-header';
import { StatusBadge } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';
import { TaskList } from '../tasks/task-list';
import { ProjectFormDialog } from './project-form-dialog';

/** One project: its details, its members and, from the next part on, its tasks. */
@Component({
  selector: 'app-project-detail',
  imports: [
    DatePipe,
    RouterLink,
    PageHeader,
    StatusBadge,
    ConfirmDialog,
    ProjectFormDialog,
    TaskList,
  ],
  templateUrl: './project-detail.html',
  styleUrl: './project-detail.scss',
})
export class ProjectDetailPage implements OnInit {
  private readonly projects = inject(ProjectService);
  private readonly people = inject(PeopleService);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  private readonly session = inject(SessionService);

  /** The ID of the project. The router fills it in from the address. */
  readonly id = input.required<string>();

  protected readonly roleLabels = ROLE_LABELS;
  protected readonly project = signal<ProjectDetail | null>(null);
  protected readonly loading = signal(true);
  protected readonly errorMessage = signal('');

  protected readonly isAdmin = computed(() => this.session.user()?.role === 'org_admin');
  protected readonly formOpen = signal(false);
  protected readonly deleteOpen = signal(false);
  protected readonly deleting = signal(false);

  /** People who could still join: everybody except the manager and the members. */
  protected readonly candidates = signal<Person[]>([]);
  protected readonly selectedPerson = signal('');
  protected readonly changingMembers = signal(false);

  /** Percent of the tasks that are done. */
  protected readonly percent = computed(() => {
    const project = this.project();
    return project && project.taskCount > 0
      ? Math.round((project.doneCount / project.taskCount) * 100)
      : 0;
  });

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.errorMessage.set('');
    this.projects.get(this.id()).subscribe({
      next: (project) => {
        this.show(project);
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.errorMessage.set(error.message);
        this.loading.set(false);
      },
    });
  }

  /** Shows a project, and loads the people who could join if the user may add them. */
  private show(project: ProjectDetail): void {
    this.project.set(project);
    this.selectedPerson.set('');
    if (!project.access.manageMembers) {
      return;
    }
    this.people.list().subscribe({
      next: (everybody) => {
        const taken = new Set([project.manager.id, ...project.members.map((member) => member.id)]);
        this.candidates.set(everybody.filter((person) => !taken.has(person.id)));
      },
      error: (error: ApiError) => this.toast.error(error.message),
    });
  }

  /** Reloads the project quietly, so that the progress follows the tasks. */
  protected refreshNumbers(): void {
    this.projects.get(this.id()).subscribe({
      next: (project) => this.project.set(project),
      error: (error: ApiError) => this.toast.error(error.message),
    });
  }

  protected onSelect(event: Event): void {
    this.selectedPerson.set((event.target as HTMLSelectElement).value);
  }

  protected onEdited(project: ProjectDetail): void {
    this.formOpen.set(false);
    this.show(project);
  }

  protected addMember(): void {
    const project = this.project();
    const userId = this.selectedPerson();
    if (!project || !userId || this.changingMembers()) {
      return;
    }
    this.changeMembers(this.projects.addMember(project.id, userId), 'The member was added.');
  }

  protected removeMember(member: Person): void {
    const project = this.project();
    if (!project || this.changingMembers()) {
      return;
    }
    this.changeMembers(
      this.projects.removeMember(project.id, member.id),
      `${member.fullName} was removed.`,
    );
  }

  /** Runs a change of the members, and then shows the project as it is now. */
  private changeMembers(request: ReturnType<ProjectService['addMember']>, message: string): void {
    this.changingMembers.set(true);
    request.subscribe({
      next: () => {
        this.toast.success(message);
        this.projects.get(this.id()).subscribe({
          next: (project) => {
            this.changingMembers.set(false);
            this.show(project);
          },
          error: (error: ApiError) => {
            this.changingMembers.set(false);
            this.toast.error(error.message);
          },
        });
      },
      error: (error: ApiError) => {
        this.changingMembers.set(false);
        this.toast.error(error.message);
        this.load(); // somebody may have changed the project in the meantime
      },
    });
  }

  protected deleteProject(): void {
    const project = this.project();
    if (!project || this.deleting()) {
      return;
    }
    this.deleting.set(true);
    this.projects.delete(project.id).subscribe({
      next: () => {
        this.toast.success(`${project.name} was deleted.`);
        void this.router.navigateByUrl('/workspace/projects');
      },
      error: (error: ApiError) => {
        this.deleting.set(false);
        this.deleteOpen.set(false);
        this.toast.error(error.message);
      },
    });
  }
}
