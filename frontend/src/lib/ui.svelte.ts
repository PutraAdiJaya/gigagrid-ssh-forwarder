// Shared UI state: toast notifications, in-app confirm dialog and the
// "unsaved changes" guard used by every modal dialog.
import { onDestroy } from 'svelte';

export type ToastKind = 'success' | 'error' | 'info';

export interface Toast {
  id: number;
  kind: ToastKind;
  message: string;
}

export interface ConfirmRequest {
  title: string;
  message: string;
  confirmLabel: string;
  cancelLabel: string;
  danger: boolean;
  resolve: (ok: boolean) => void;
}

export const ui = $state({
  toasts: [] as Toast[],
  confirm: null as ConfirmRequest | null,
  // id -> dirty flag for every open dialog
  dirty: {} as Record<string, boolean>,
});

let nextId = 1;

export function toast(message: string, kind: ToastKind = 'success', ms?: number) {
  const id = nextId++;
  ui.toasts.push({ id, kind, message });
  setTimeout(() => dismissToast(id), ms ?? (kind === 'error' ? 6000 : 2800));
}

export function toastError(prefix: string, e: unknown) {
  const msg = e instanceof Error ? e.message : typeof e === 'string' ? e : JSON.stringify(e);
  toast(msg ? `${prefix}: ${msg}` : prefix, 'error');
}

export function dismissToast(id: number) {
  const i = ui.toasts.findIndex((t) => t.id === id);
  if (i >= 0) ui.toasts.splice(i, 1);
}

export function confirmDialog(opts: {
  title?: string;
  message: string;
  confirmLabel?: string;
  cancelLabel?: string;
  danger?: boolean;
}): Promise<boolean> {
  // Only one confirm at a time; a pending one is treated as cancelled.
  ui.confirm?.resolve(false);
  return new Promise((resolve) => {
    ui.confirm = {
      title: opts.title ?? 'Are you sure?',
      message: opts.message,
      confirmLabel: opts.confirmLabel ?? 'OK',
      cancelLabel: opts.cancelLabel ?? 'Cancel',
      danger: opts.danger ?? false,
      resolve: (ok: boolean) => {
        ui.confirm = null;
        resolve(ok);
      },
    };
  });
}

export function confirmDiscard(): Promise<boolean> {
  return confirmDialog({
    title: 'Discard unsaved changes?',
    message: 'You have unsaved changes in this dialog. If you leave now they will be lost.',
    confirmLabel: 'Discard',
    cancelLabel: 'Keep editing',
    danger: true,
  });
}

export function anyDirty(): boolean {
  return Object.values(ui.dirty).some(Boolean);
}

// id -> function that closes that dialog without asking
const closers: Record<string, () => void> = {};

/** Close every dialog that has unsaved input, discarding it (no prompt). */
export function discardAll() {
  for (const [id, dirty] of Object.entries(ui.dirty)) {
    if (dirty) closers[id]?.();
  }
}

let guardSeq = 0;

/**
 * Guard a modal against losing unsaved input. Must be called during component
 * initialisation. Use `requestClose` for X / Cancel, spread the overlay
 * handlers on the backdrop and the keydown handler on <svelte:window>.
 */
export function modalGuard(isDirty: () => boolean, close: () => void) {
  const id = `dlg${++guardSeq}`;
  let downOnOverlay = false;
  let closing = false;

  $effect(() => {
    ui.dirty[id] = isDirty();
  });
  closers[id] = () => {
    ui.dirty[id] = false;
    close();
  };
  onDestroy(() => {
    delete ui.dirty[id];
    delete closers[id];
  });

  async function requestClose() {
    if (closing) return;
    if (!isDirty()) {
      close();
      return;
    }
    closing = true;
    try {
      if (await confirmDiscard()) {
        ui.dirty[id] = false;
        close();
      }
    } finally {
      closing = false;
    }
  }

  return {
    requestClose,
    /** Close without asking (after a successful save). */
    closeNow() {
      ui.dirty[id] = false;
      close();
    },
    overlayMousedown(e: MouseEvent) {
      // Only a click that both starts and ends on the backdrop counts; a text
      // selection dragged out of an input must not close the dialog.
      downOnOverlay = e.target === e.currentTarget;
    },
    overlayClick(e: MouseEvent) {
      if (downOnOverlay && e.target === e.currentTarget) requestClose();
      downOnOverlay = false;
    },
    keydown(e: KeyboardEvent) {
      if (e.key === 'Escape' && !ui.confirm) {
        e.preventDefault();
        requestClose();
      }
    },
  };
}
