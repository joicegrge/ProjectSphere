import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { toParams } from '../http/params';
import { Page } from '../models/api.models';
import { Attachment, AttachmentList, Comment } from '../models/collaboration.models';

/** Comments and files of tasks. The backend checks that the user may see the task. */
@Injectable({ providedIn: 'root' })
export class CollaborationService {
  private readonly http = inject(HttpClient);

  listComments(taskId: string, page: number, pageSize: number): Observable<Page<Comment>> {
    return this.http.get<Page<Comment>>(`/api/v1/tasks/${taskId}/comments`, {
      params: toParams({ page, pageSize }),
    });
  }

  addComment(taskId: string, body: string): Observable<Comment> {
    return this.http.post<Comment>(`/api/v1/tasks/${taskId}/comments`, { body });
  }

  editComment(id: string, body: string): Observable<Comment> {
    return this.http.put<Comment>(`/api/v1/comments/${id}`, { body });
  }

  deleteComment(id: string): Observable<void> {
    return this.http.delete<void>(`/api/v1/comments/${id}`);
  }

  listFiles(taskId: string): Observable<AttachmentList> {
    return this.http.get<AttachmentList>(`/api/v1/tasks/${taskId}/attachments`);
  }

  /** The file travels as a form field called "file". */
  upload(taskId: string, file: File): Observable<Attachment> {
    const form = new FormData();
    form.append('file', file, file.name);
    return this.http.post<Attachment>(`/api/v1/tasks/${taskId}/attachments`, form);
  }

  deleteFile(id: string): Observable<void> {
    return this.http.delete<void>(`/api/v1/attachments/${id}`);
  }

  /**
   * Downloads through the app and not through a plain link, because the request must
   * carry the login token. The result is the content of the file.
   */
  download(id: string): Observable<Blob> {
    return this.http.get(`/api/v1/attachments/${id}/download`, { responseType: 'blob' });
  }
}
