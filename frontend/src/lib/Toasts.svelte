<script lang="ts">
  import { ui, dismissToast } from './ui.svelte';
  import { CheckCircle2, XCircle, Info, X } from 'lucide-svelte';
</script>

<div class="toasts" aria-live="polite">
  {#each ui.toasts as t (t.id)}
    <div class="toast toast-{t.kind}" role={t.kind === 'error' ? 'alert' : 'status'}>
      <span class="icon">
        {#if t.kind === 'success'}<CheckCircle2 size={16} />{:else if t.kind === 'error'}<XCircle size={16} />{:else}<Info size={16} />{/if}
      </span>
      <span class="msg">{t.message}</span>
      <button class="close" onclick={() => dismissToast(t.id)} title="Dismiss"><X size={14} /></button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    right: 20px;
    bottom: 20px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    z-index: 400;
    max-width: 420px;
  }
  .toast {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 10px 12px;
    border-radius: var(--radius);
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-left-width: 4px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.45);
    font-size: 13px;
    animation: slide-in 0.18s ease-out;
  }
  .toast-success { border-left-color: var(--success); }
  .toast-success .icon { color: var(--success); }
  .toast-error { border-left-color: var(--error); }
  .toast-error .icon { color: var(--error); }
  .toast-info { border-left-color: var(--accent); }
  .toast-info .icon { color: var(--accent); }
  .icon { display: flex; margin-top: 1px; }
  .msg { flex: 1; word-break: break-word; }
  .close { padding: 2px; background: transparent; color: var(--text-muted); display: flex; }
  .close:hover { color: var(--text-primary); }
  @keyframes slide-in {
    from { transform: translateY(8px); opacity: 0; }
    to { transform: none; opacity: 1; }
  }
</style>
