import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { ApiError, SupportView } from '../../core/models/api.models';
import { SupportService } from '../../core/services/support.service';
import { DataTable, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { PageHeader } from '../../shared/page-header/page-header';
import { StatCard } from '../../shared/stat-card/stat-card';
import { StatusBadge } from '../../shared/status-badge/status-badge';

type Project = SupportView['newestProjects'][number];

/** Read-only view of an organization, available only while its access is approved. */
@Component({
  selector: 'app-support-workspace',
  imports: [DatePipe, RouterLink, PageHeader, StatCard, DataTable, TableCell, StatusBadge],
  templateUrl: './support-workspace.html',
})
export class SupportWorkspace implements OnInit {
  private readonly support = inject(SupportService);

  /** The ID of the request. The router fills it in from the address. */
  readonly id = input.required<string>();

  protected readonly view = signal<SupportView | null>(null);
  protected readonly loading = signal(true);
  protected readonly errorMessage = signal('');

  protected readonly columns: TableColumn<Project>[] = [
    { key: 'name', label: 'Project', text: (project) => project.name },
    { key: 'status', label: 'Status' },
    { key: 'priority', label: 'Priority' },
  ];

  ngOnInit(): void {
    this.support.view(this.id()).subscribe({
      next: (view) => {
        this.view.set(view);
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.errorMessage.set(error.message);
        this.loading.set(false);
      },
    });
  }
}
