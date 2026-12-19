/** What each permission code means, in words, and the group it belongs to. */
export interface PermissionLabel {
  group: string;
  label: string;
  hint: string;
}

/** The order here is the order on the page. */
export const PERMISSION_LABELS: Record<string, PermissionLabel> = {
  'project.create': { group: 'Projects', label: 'Create projects', hint: 'Start a new project.' },
  'project.update': {
    group: 'Projects',
    label: 'Edit projects',
    hint: 'Change dates, priority and status.',
  },
  'project.delete': {
    group: 'Projects',
    label: 'Delete projects',
    hint: 'Remove a project with its tasks.',
  },
  'project.manage_members': {
    group: 'Projects',
    label: 'Manage project members',
    hint: 'Add and remove the people of a project.',
  },
  'task.create': { group: 'Tasks', label: 'Create tasks', hint: 'Add tasks and assign them.' },
  'task.update': {
    group: 'Tasks',
    label: 'Edit all tasks',
    hint: 'Change any task. People can always update the status of their own tasks.',
  },
  'task.delete': { group: 'Tasks', label: 'Delete tasks', hint: 'Remove a task.' },
  'comment.create': { group: 'Collaboration', label: 'Write comments', hint: 'Discuss tasks.' },
  'file.upload': { group: 'Collaboration', label: 'Upload files', hint: 'Attach files to tasks.' },
  'audit.view': { group: 'Administration', label: 'View the audit log', hint: 'See who did what.' },
};

/** Falls back to the code itself, so a new permission never breaks the page. */
export function labelOf(key: string): PermissionLabel {
  return PERMISSION_LABELS[key] ?? { group: 'Other', label: key, hint: '' };
}
