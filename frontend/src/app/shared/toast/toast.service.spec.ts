import { TestBed } from '@angular/core/testing';

import { ToastService } from './toast.service';

describe('ToastService', () => {
  it('removes success messages by itself, but keeps errors', () => {
    vi.useFakeTimers();
    try {
      const service = TestBed.inject(ToastService);
      service.success('Saved.');
      service.error('Failed.');
      expect(service.toasts()).toHaveLength(2);

      vi.advanceTimersByTime(60_000);
      expect(service.toasts().map((toast) => toast.message)).toEqual(['Failed.']);

      service.dismiss(service.toasts()[0].id);
      expect(service.toasts()).toHaveLength(0);
    } finally {
      vi.useRealTimers();
    }
  });
});
