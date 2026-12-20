import { Person } from './projects.models';

// Comments and files on tasks (Go: dto/collaboration.go).

export interface Comment {
  id: string;
  body: string;
  author: Person;
  createdAt: string;
  /** True when the author changed the text after writing it. */
  edited: boolean;
  access: { edit: boolean; delete: boolean };
}

export interface Attachment {
  id: string;
  fileName: string;
  contentType: string;
  sizeBytes: number;
  uploadedBy: Person;
  createdAt: string;
  access: { delete: boolean };
}

/** The files of a task and the size limit for new ones. */
export interface AttachmentList {
  items: Attachment[];
  maxUploadMb: number;
}
