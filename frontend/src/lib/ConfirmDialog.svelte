<script lang="ts">
  import { ui } from './ui.svelte';
  import { AlertTriangle } from 'lucide-svelte';

  let keepBtn: HTMLButtonElement | undefined = $state();

  $effect(() => {
    if (ui.confirm && keepBtn) keepBtn.focus();
  });

  function onKeydown(e: KeyboardEvent) {
    if (!ui.confirm) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      ui.confirm.resolve(false);
    }
  }
</script>

<svelte:window onkeydowncapture={onKeydown} />

{#if ui.confirm}
  <div class="confirm-overlay" role="presentation">
    <div class="confirm" role="alertdialog" aria-modal="true" aria-labelledby="confirm-title" aria-describedby="confirm-msg">
      <div class="confirm-head">
        <span class="icon" class:danger={ui.confirm.danger}><AlertTriangle size={18} /></span>
        <h3 id="confirm-title">{ui.confirm.title}</h3>
      </div>
      <p id="confirm-msg">{ui.confirm.message}</p>
      <div class="confirm-actions">
        <button bind:this={keepBtn} class="btn-secondary" onclick={() => ui.confirm?.resolve(false)}>
          {ui.confirm.cancelLabel}
        </button>
        <button class={ui.confirm.danger ? 'btn-danger' : 'btn-primary'} onclick={() => ui.confirm?.resolve(true)}>
          {ui.confirm.confirmLabel}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .confirm-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.55);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 300;
  }
  .confirm {
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    width: 90%;
    max-width: 400px;
    padding: 20px;
    box-shadow: 0 16px 40px rgba(0, 0, 0, 0.5);
  }
  .confirm-head { display: flex; align-items: center; gap: 10px; margin-bottom: 10px; }
  .confirm-head h3 { font-size: 15px; font-weight: 600; }
  .icon { color: var(--warning); display: flex; }
  .icon.danger { color: var(--error); }
  p { color: var(--text-secondary); font-size: 13px; line-height: 1.5; }
  .confirm-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 20px; }
</style>
