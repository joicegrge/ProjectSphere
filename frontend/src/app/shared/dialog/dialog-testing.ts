/**
 * Test helper. The test environment (jsdom) does not implement the methods of the
 * browser's <dialog> element, so tests that open a dialog call this first.
 */
export function stubDialogElement(): void {
  HTMLDialogElement.prototype.showModal = function showModal(this: HTMLDialogElement) {
    this.setAttribute('open', '');
  };
  HTMLDialogElement.prototype.close = function close(this: HTMLDialogElement) {
    this.removeAttribute('open');
  };
}
