/**
 * Wires a native modal `<dialog>` element: defers `showModal()` by one animation frame
 * so click-triggered opens don't immediately light-dismiss, handles `close`, and adds
 * a Safari fallback for `closedby="any"`.
 */
export function attachModalDialog(dialog: HTMLDialogElement, onClose: () => void): () => void {
  const rafId = requestAnimationFrame(() => {
    if (dialog.isConnected && !dialog.open) {
      dialog.showModal();
    }
  });

  const handleClose = () => {
    dialog.returnValue = '';
    onClose();
  };
  dialog.addEventListener('close', handleClose);

  let cleanupBackdrop: (() => void) | undefined;
  if (!('closedBy' in HTMLDialogElement.prototype)) {
    const outside = (e: PointerEvent) => {
      const r = dialog.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    let pressedOutside = false;
    const onDown = (e: PointerEvent) => {
      pressedOutside = outside(e);
    };
    const onUp = (e: PointerEvent) => {
      if (pressedOutside && outside(e)) {
        dialog.close();
      }
    };
    dialog.addEventListener('pointerdown', onDown);
    dialog.addEventListener('pointerup', onUp);
    cleanupBackdrop = () => {
      dialog.removeEventListener('pointerdown', onDown);
      dialog.removeEventListener('pointerup', onUp);
    };
  }

  return () => {
    cancelAnimationFrame(rafId);
    dialog.removeEventListener('close', handleClose);
    cleanupBackdrop?.();
  };
}
