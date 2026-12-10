<script lang="ts">
  import type { AppSettings } from './types';
  import { GetSettings, UpdateSettings, GetConfigPath } from '../../wailsjs/go/main/App';
  import { onMount } from 'svelte';
  import { X } from 'lucide-svelte';
  import { modalGuard, toast } from './ui.svelte';

  interface Props {
    onClose: () => void;
  }

  let { onClose }: Props = $props();

  let keepaliveInterval = $state(60);
  let minimizeToTray = $state(true);
  let startMinimized = $state(false);
  let startOnBoot = $state(false);
  let closeAction = $state<'ask' | 'tray' | 'exit'>('ask');
  let configPath = $state('');
  let saving = $state(false);
  let saved = $state(false);
  let loaded = $state(false);
  let initialSnapshot = $state('');

  function snapshot() {
    return JSON.stringify([keepaliveInterval, minimizeToTray, startMinimized, startOnBoot, closeAction]);
  }
  const guard = modalGuard(() => loaded && !saving && snapshot() !== initialSnapshot, () => onClose());

  onMount(async () => {
    const settings = await GetSettings();
    keepaliveInterval = settings.keepaliveInterval;
    minimizeToTray = settings.minimizeToTray;
    startMinimized = settings.startMinimized;
    startOnBoot = settings.startOnBoot;
    closeAction = (settings.closeAction as 'ask' | 'tray' | 'exit') || 'ask';
    configPath = await GetConfigPath();
    initialSnapshot = snapshot();
    loaded = true;
  });

  async function handleSave() {
    saving = true;
    try {
      await UpdateSettings({
        keepaliveInterval,
        minimizeToTray,
        startMinimized,
        startOnBoot,
        closeAction,
      });
      initialSnapshot = snapshot();
      saved = true;
      setTimeout(() => saved = false, 2000);
      toast('Settings saved');
    } catch (e: any) {
      toast(`Could not save settings: ${String(e?.message ?? e)}`, 'error');
    } finally {
      saving = false;
    }
  }
</script>

<svelte:window onkeydown={guard.keydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="modal-overlay" onmousedown={guard.overlayMousedown} onclick={guard.overlayClick}>
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="modal" onclick={(e) => e.stopPropagation()}>
    <div class="modal-header">
      <h2>Settings</h2>
      <button class="btn-icon" onclick={guard.requestClose} title="Close">
        <X size={18} />
      </button>
    </div>

    <div class="modal-body">
      <div class="form-group">
        <label for="keepalive">SSH Keepalive Interval (seconds)</label>
        <input id="keepalive" type="number" bind:value={keepaliveInterval} min="10" max="300" />
        <span class="hint">How often to send keepalive packets (10-300 seconds)</span>
      </div>

      <div class="form-group">
        <label for="closeAction">When I click the window close (X) button</label>
        <select id="closeAction" bind:value={closeAction}>
          <option value="ask">Ask every time</option>
          <option value="tray">Minimize to tray (keep tunnels running)</option>
          <option value="exit">Exit the app (stop all tunnels)</option>
        </select>
      </div>

      <div class="form-group">
        <div class="checkbox-wrapper">
          <input id="minimizeToTray" type="checkbox" bind:checked={minimizeToTray} />
          <label for="minimizeToTray">Minimize button hides the window to the system tray</label>
        </div>
      </div>

      <div class="form-group">
        <div class="checkbox-wrapper">
          <input id="startMinimized" type="checkbox" bind:checked={startMinimized} />
          <label for="startMinimized">Start hidden in the system tray (Windows)</label>
        </div>
      </div>

      <div class="form-group">
        <div class="checkbox-wrapper">
          <input id="startOnBoot" type="checkbox" bind:checked={startOnBoot} />
          <label for="startOnBoot">Start on system boot</label>
        </div>
      </div>

      <div class="section-divider"></div>

      <div class="form-group">
        <span class="form-label">Config File Location</span>
        <code class="config-path">{configPath}</code>
      </div>
    </div>

    <div class="modal-footer">
      {#if saved}
        <span class="saved-msg">Settings saved!</span>
      {/if}
      <button type="button" class="btn-secondary" onclick={guard.requestClose}>Close</button>
      <button type="button" class="btn-primary" onclick={handleSave} disabled={saving}>
        {saving ? 'Saving...' : 'Save'}
      </button>
    </div>
  </div>
</div>

<style>
  .hint {
    display: block;
    font-size: 11px;
    color: var(--text-muted);
    margin-top: 4px;
  }

  .section-divider {
    height: 1px;
    background: var(--border);
    margin: 24px 0;
  }

  .form-label {
    display: block;
    margin-bottom: 8px;
    color: var(--text-secondary);
    font-size: 12px;
    font-weight: 500;
  }

  .config-path {
    display: block;
    font-family: 'SF Mono', Monaco, 'Cascadia Code', monospace;
    font-size: 12px;
    color: var(--text-secondary);
    background: var(--bg-primary);
    padding: 8px 12px;
    border-radius: var(--radius);
    word-break: break-all;
  }

  .saved-msg {
    color: var(--success);
    font-size: 13px;
    margin-right: auto;
  }
</style>
