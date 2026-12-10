<script lang="ts">
  import { Minimize2, Power, X } from 'lucide-svelte';
  import type { CloseChoice } from './types';

  interface Props {
    trayAvailable: boolean;
    runningCount: number;
    onChoose: (choice: CloseChoice, remember: boolean) => void;
  }

  let { trayAvailable, runningCount, onChoose }: Props = $props();

  let remember = $state(false);
  let trayBtn: HTMLButtonElement | undefined = $state();

  $effect(() => {
    trayBtn?.focus();
  });

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      onChoose('cancel', false);
    }
  }
</script>

<svelte:window onkeydowncapture={onKeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="close-overlay" role="presentation" onclick={(e) => e.target === e.currentTarget && onChoose('cancel', false)}>
  <div class="close-dialog" role="alertdialog" aria-modal="true" aria-labelledby="close-title">
    <div class="head">
      <h3 id="close-title">Close SSH Tunnel Manager?</h3>
      <button class="btn-icon" onclick={() => onChoose('cancel', false)} title="Cancel"><X size={16} /></button>
    </div>
    <p class="msg">
      {#if runningCount > 0}
        {runningCount} tunnel{runningCount === 1 ? ' is' : 's are'} active.
        {trayAvailable ? 'Minimize to the tray to keep them running, or exit to stop them.' : 'Minimize to keep them running, or exit to stop them.'}
      {:else}
        {trayAvailable ? 'Keep the app running in the system tray, or exit completely?' : 'Minimize the window, or exit completely?'}
      {/if}
    </p>

    <div class="choices">
      <button bind:this={trayBtn} class="choice" onclick={() => onChoose('tray', remember)}>
        <Minimize2 size={18} />
        <span>
          <strong>{trayAvailable ? 'Minimize to tray' : 'Minimize'}</strong>
          <small>Tunnels keep running</small>
        </span>
      </button>
      <button class="choice danger" onclick={() => onChoose('exit', remember)}>
        <Power size={18} />
        <span>
          <strong>Exit app</strong>
          <small>Stop all tunnels and quit</small>
        </span>
      </button>
    </div>

    <div class="foot">
      <label class="remember">
        <input type="checkbox" bind:checked={remember} />
        <span>Remember my choice <em>(change it later in Settings)</em></span>
      </label>
      <button class="btn-secondary" onclick={() => onChoose('cancel', false)}>Cancel</button>
    </div>
  </div>
</div>

<style>
  .close-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.55);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 310;
  }
  .close-dialog {
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    width: 92%;
    max-width: 440px;
    padding: 16px 18px;
    box-shadow: 0 16px 40px rgba(0, 0, 0, 0.5);
  }
  .head { display: flex; align-items: center; justify-content: space-between; }
  .head h3 { font-size: 15px; font-weight: 600; }
  .msg { color: var(--text-secondary); font-size: 13px; margin: 8px 0 14px; line-height: 1.45; }
  .choices { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
  .choice {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    background: var(--bg-primary);
    border: 1px solid var(--border);
    color: var(--text-primary);
    text-align: left;
  }
  .choice span { display: flex; flex-direction: column; gap: 2px; }
  .choice small { color: var(--text-muted); font-size: 11px; }
  .choice:hover, .choice:focus-visible { border-color: var(--accent); outline: none; }
  .choice.danger:hover, .choice.danger:focus-visible { border-color: var(--error); }
  .choice.danger :global(svg) { color: var(--error); }
  .choice :global(svg) { color: var(--accent); flex-shrink: 0; }
  .foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: 14px; }
  .remember { display: flex; align-items: center; gap: 8px; margin: 0; color: var(--text-primary); font-size: 12px; cursor: pointer; }
  .remember input { width: 14px; height: 14px; accent-color: var(--accent); }
  .remember em { color: var(--text-muted); font-style: normal; }
</style>
