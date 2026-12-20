import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { Comment } from '../../core/models/collaboration.models';
import { CollaborationService } from '../../core/services/collaboration.service';
import { SessionService } from '../../core/services/session.service';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { ToastService } from '../../shared/toast/toast.service';

const PAGE_SIZE = 20;
const MAX_LENGTH = 5000;

/** The comments of one task, oldest first, with a box to write a new one. */
@Component({
  selector: 'app-task-comments',
  imports: [DatePipe, ReactiveFormsModule, ConfirmDialog],
  templateUrl: './task-comments.html',
  styleUrl: './task-comments.scss',
})
export class TaskComments implements OnInit {
  private readonly service = inject(CollaborationService);
  private readonly toast = inject(ToastService);
  private readonly fb = inject(FormBuilder);
  protected readonly canWrite = inject(SessionService).can('comment.create');

  readonly taskId = input.required<string>();

  protected readonly comments = signal<Comment[]>([]);
  protected readonly total = signal(0);
  protected readonly loading = signal(true);
  protected readonly errorMessage = signal('');
  protected readonly sending = signal(false);
  /** The comment that is being edited, if any. */
  protected readonly editingId = signal<string | null>(null);
  protected readonly toDelete = signal<Comment | null>(null);
  protected readonly deleting = signal(false);

  protected readonly maxLength = MAX_LENGTH;
  protected readonly newComment = this.fb.nonNullable.group({
    body: ['', [Validators.required, Validators.maxLength(MAX_LENGTH)]],
  });
  protected readonly editor = this.fb.nonNullable.group({
    body: ['', [Validators.required, Validators.maxLength(MAX_LENGTH)]],
  });

  private page = 1;

  ngOnInit(): void {
    this.load();
  }

  protected hasMore(): boolean {
    return this.comments().length < this.total();
  }

  protected load(): void {
    this.page = 1;
    this.fetch(true);
  }

  protected loadMore(): void {
    this.page += 1;
    this.fetch(false);
  }

  private fetch(replace: boolean): void {
    this.loading.set(true);
    this.errorMessage.set('');
    this.service.listComments(this.taskId(), this.page, PAGE_SIZE).subscribe({
      next: (result) => {
        this.comments.update((current) => (replace ? result.items : [...current, ...result.items]));
        this.total.set(result.total);
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.errorMessage.set(error.message);
        this.loading.set(false);
      },
    });
  }

  protected send(): void {
    if (this.newComment.invalid || this.sending()) {
      return;
    }
    this.sending.set(true);
    this.service.addComment(this.taskId(), this.newComment.getRawValue().body).subscribe({
      next: (created) => {
        // The new comment is the newest, so it belongs at the end of the list.
        this.comments.update((current) => [...current, created]);
        this.total.update((count) => count + 1);
        this.newComment.reset();
        this.sending.set(false);
      },
      error: (error: ApiError) => {
        this.toast.error(error.message);
        this.sending.set(false);
      },
    });
  }

  protected startEdit(comment: Comment): void {
    this.editor.setValue({ body: comment.body });
    this.editingId.set(comment.id);
  }

  protected saveEdit(): void {
    const id = this.editingId();
    if (!id || this.editor.invalid || this.sending()) {
      return;
    }
    this.sending.set(true);
    this.service.editComment(id, this.editor.getRawValue().body).subscribe({
      next: (saved) => {
        this.comments.update((list) => list.map((item) => (item.id === saved.id ? saved : item)));
        this.editingId.set(null);
        this.sending.set(false);
      },
      error: (error: ApiError) => {
        this.toast.error(error.message);
        this.sending.set(false);
      },
    });
  }

  protected confirmDelete(): void {
    const comment = this.toDelete();
    if (!comment) {
      return;
    }
    this.deleting.set(true);
    this.service.deleteComment(comment.id).subscribe({
      next: () => {
        this.comments.update((list) => list.filter((item) => item.id !== comment.id));
        this.total.update((count) => count - 1);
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
