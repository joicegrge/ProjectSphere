import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';

import { ApiError } from '../../core/models/api.models';
import { Attachment } from '../../core/models/collaboration.models';
import { CollaborationService } from '../../core/services/collaboration.service';
import { SessionService } from '../../core/services/session.service';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { ToastService } from '../../shared/toast/toast.service';

/** Shows a size such as 1.5 MB. */
export function formatSize(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`;
  }
  if (bytes < 1024 * 1024) {
    return `${(bytes / 1024).toFixed(1)} KB`;
  }
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/** The files of one task: list, upload, download and delete. */
@Component({
  selector: 'app-task-files',
  imports: [DatePipe, ConfirmDialog],
  templateUrl: './task-files.html',
  styleUrl: './task-comments.scss',
})
export class TaskFiles implements OnInit {
  private readonly service = inject(CollaborationService);
  private readonly toast = inject(ToastService);
  protected readonly canUpload = inject(SessionService).can('file.upload');

  readonly taskId = input.required<string>();

  protected readonly files = signal<Attachment[]>([]);
  protected readonly maxMb = signal(10);
  protected readonly loading = signal(true);
  protected readonly errorMessage = signal('');
  protected readonly uploading = signal(false);
  protected readonly toDelete = signal<Attachment | null>(null);
  protected readonly deleting = signal(false);
  protected readonly size = formatSize;

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.errorMessage.set('');
    this.service.listFiles(this.taskId()).subscribe({
      next: (list) => {
        this.files.set(list.items);
        this.maxMb.set(list.maxUploadMb);
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.errorMessage.set(error.message);
        this.loading.set(false);
      },
    });
  }

  protected onChosen(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = ''; // lets the same file be chosen again
    if (!file) {
      return;
    }
    // The same limit is checked by the server. Checking here only saves a long upload.
    if (file.size > this.maxMb() * 1024 * 1024) {
      this.toast.error(`The file is larger than ${this.maxMb()} MB.`);
      return;
    }
    this.uploading.set(true);
    this.service.upload(this.taskId(), file).subscribe({
      next: (created) => {
        this.files.update((list) => [created, ...list]);
        this.uploading.set(false);
        this.toast.success('The file was uploaded.');
      },
      error: (error: ApiError) => {
        this.toast.error(error.message);
        this.uploading.set(false);
      },
    });
  }

  /** Fetches the file with the login token, then hands it to the browser to save. */
  protected download(file: Attachment): void {
    this.service.download(file.id).subscribe({
      next: (content) => {
        const url = URL.createObjectURL(content);
        const link = document.createElement('a');
        link.href = url;
        link.download = file.fileName;
        link.click();
        URL.revokeObjectURL(url);
      },
      error: (error: ApiError) => this.toast.error(error.message),
    });
  }

  protected confirmDelete(): void {
    const file = this.toDelete();
    if (!file) {
      return;
    }
    this.deleting.set(true);
    this.service.deleteFile(file.id).subscribe({
      next: () => {
        this.files.update((list) => list.filter((item) => item.id !== file.id));
        this.toDelete.set(null);
        this.deleting.set(false);
      },
      error: (error: ApiError) => {
        this.toast.error(error.message);
        this.toDelete.set(null);
        this.deleting.set(false);
      },
    });
  }
}
