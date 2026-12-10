<script lang="ts">
  import { onMount } from 'svelte';
  import {
    ExportSSHCommands, ExportSSHConfig, SaveSSHConfigAs, AppendSSHConfig, SelectSSHConfigFile,
    DefaultSSHConfigPath, CopyToClipboard,
  } from '../../wailsjs/go/main/App';
  import type { TunnelProfile, ExportResult } from './types';
  import { X, Copy, Save, FilePlus, TerminalSquare, FileCode, Check } from 'lucide-svelte';
  import { modalGuard, toast } from './ui.svelte';

  interface Props {
    mode: 'command' | 'config';
    tunnels: TunnelProfile[];
    selectedIds: string[];
    singleId?: string | null;
    onClose: () => void;
  }

  let { mode, tunnels, selectedIds, singleId = null, onClose }: Props = $props();

  let activeTab = $state<'command' | 'config'>('command');
  let scope = $state<'all' | 'selected' | 'single'>('all');
  let singleChoice = $state('');
  let style = $state<'posix' | 'windows'>(navigator.userAgent.includes('Windows') ? 'windows' : 'posix');
  let comments = $state(true);
  let result = $state<ExportResult | null>(null);
  let error = $state('');
  let status = $state('');
  let copied = $state(false);
  let defaultConfigPath = $state('~/.ssh/config');
  let ready = $state(false);

  onMount(async () => {
    activeTab = mode;
    if (singleId) {
      scope = 'single';
      singleChoice = singleId;
    } else if (selectedIds.length > 0) {
      scope = 'selected';
    }
    if (!singleChoice && tunnels.length > 0) singleChoice = tunnels[0].id;
    try {
      defaultConfigPath = await DefaultSSHConfigPath();
    } catch {}
    ready = true;
  });

  // Export output is generated, never typed, so there is nothing to lose: close immediately.
  const guard = modalGuard(() => false, () => onClose());

  let ids = $derived(scope === 'all' ? [] : scope === 'selected' ? selectedIds : singleChoice ? [singleChoice] : []);

  async function regenerate() {
    error = '';
    status = '';
    copied = false;
    try {
      if (activeTab === 'command') {
        result = (await ExportSSHCommands(ids, style, comments)) as unknown as ExportResult;
      } else {
        result = (await ExportSSHConfig(ids)) as unknown as ExportResult;
      }
    } catch (e: any) {
      result = null;
      error = String(e?.message ?? e);
    }
  }

  $effect(() => {
    // Re-run whenever any input changes.
    void [ready, activeTab, scope, singleChoice, style, comments, ids.join(',')];
    if (ready) regenerate();
  });

  async function copy() {
    if (!result) return;
    try {
      try {
        await CopyToClipboard(result.text);
      } catch {
        await navigator.clipboard.writeText(result.text);
      }
    } catch (e: any) {
      toast(`Copy failed: ${String(e?.message ?? e)}`, 'error');
      return;
    }
    toast(activeTab === 'command' ? 'SSH command copied to clipboard' : 'SSH config copied to clipboard');
    copied = true;
    setTimeout(() => (copied = false), 1500);
  }

  function describeWrite(r: ExportResult, verb: string) {
    status = `${verb} ${r.aliases.length} Host block(s) to ${r.path}` + (r.backup ? ` (backup: ${r.backup})` : '');
  }

  async function saveAs() {
    error = '';
    try {
      const r = (await SaveSSHConfigAs(ids)) as unknown as ExportResult;
      if (r && r.path) {
        describeWrite(r, 'Saved');
        toast(`Saved SSH config to ${r.path}` + (r.backup ? ' (backup created)' : ''));
      }
    } catch (e: any) {
      error = String(e?.message ?? e);
      toast(`Save failed: ${error}`, 'error');
    }
  }

  async function appendTo(path: string) {
    error = '';
    try {
      const r = (await AppendSSHConfig(ids, path)) as unknown as ExportResult;
      await regenerate();
      status = `Appended ${r.aliases.join(', ')} to ${r.path}` + (r.backup ? ` (backup: ${r.backup})` : '');
      toast(`Appended ${r.aliases.length} Host block(s) to ${r.path}`);
    } catch (e: any) {
      error = String(e?.message ?? e);
      toast(`Append failed: ${error}`, 'error');
    }
  }

  async function appendToChosen() {
    const path = await SelectSSHConfigFile();
    if (path) await appendTo(path);
  }
</script>

<svelte:window onkeydown={guard.keydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="modal-overlay" onmousedown={guard.overlayMousedown} onclick={guard.overlayClick}>
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="modal wide" onclick={(e) => e.stopPropagation()}>
    <div class="modal-header">
      <h2>Export tunnels</h2>
      <button class="btn-icon" onclick={guard.requestClose} title="Close"><X size={18} /></button>
    </div>

    <div class="tabs">
      <button class="tab" class:active={activeTab === 'command'} onclick={() => (activeTab = 'command')}>
        <TerminalSquare size={14} /> As SSH command
      </button>
      <button class="tab" class:active={activeTab === 'config'} onclick={() => (activeTab = 'config')}>
        <FileCode size={14} /> As SSH config
      </button>
    </div>

    <div class="modal-body">
      <div class="options">
        <div class="scope">
          <label class="radio"><input type="radio" bind:group={scope} value="all" /> All ({tunnels.length})</label>
          <label class="radio" class:disabled={selectedIds.length === 0}>
            <input type="radio" bind:group={scope} value="selected" disabled={selectedIds.length === 0} /> Selected ({selectedIds.length})
          </label>
          <label class="radio"><input type="radio" bind:group={scope} value="single" /> One:</label>
          <select bind:value={singleChoice} disabled={scope !== 'single'} class="single-select">
            {#each tunnels as t (t.id)}
              <option value={t.id}>{t.name}</option>
            {/each}
          </select>
        </div>
        {#if activeTab === 'command'}
          <div class="scope">
            <label for="shellStyle" class="inline-label">Shell</label>
            <select id="shellStyle" bind:value={style} class="style-select">
              <option value="posix">bash / zsh (POSIX quoting)</option>
              <option value="windows">PowerShell / cmd (double quotes)</option>
            </select>
            <label class="radio"><input type="checkbox" bind:checked={comments} /> Include # comments</label>
          </div>
        {/if}
      </div>

      {#if error}<div class="error-banner">{error}</div>{/if}

      <textarea class="mono output" readonly rows="12" value={result?.text ?? ''}></textarea>
      <p class="hint">
        {#if activeTab === 'command'}
          Tunnels sharing the same SSH host, user, key and jump host are combined into one command. Passwords and passphrases are never exported.
        {:else}
          Start a tunnel with <code>ssh -N &lt;alias&gt;</code>. Aliases already in {defaultConfigPath} get a numeric suffix. Passwords and passphrases are never exported.
        {/if}
      </p>
      {#if status}<div class="ok-banner">{status}</div>{/if}
    </div>

    <div class="modal-footer">
      {#if activeTab === 'config'}
        <button class="btn-secondary icon-btn" onclick={saveAs} disabled={!result || result.count === 0}>
          <Save size={14} /> Save as file…
        </button>
        <button class="btn-secondary icon-btn" onclick={() => appendTo('')} disabled={!result || result.count === 0} title={defaultConfigPath}>
          <FilePlus size={14} /> Append to ~/.ssh/config
        </button>
        <button class="btn-secondary icon-btn" onclick={appendToChosen} disabled={!result || result.count === 0}>
          <FilePlus size={14} /> Append to other file…
        </button>
      {/if}
      <button class="btn-primary icon-btn" onclick={copy} disabled={!result || result.count === 0}>
        {#if copied}<Check size={14} /> Copied{:else}<Copy size={14} /> Copy to clipboard{/if}
      </button>
    </div>
  </div>
</div>

<style>
  .modal.wide { max-width: 820px; }
  .tab { display: inline-flex; align-items: center; gap: 6px; }
  .options { display: flex; flex-direction: column; gap: 10px; margin-bottom: 12px; }
  .scope { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; }
  .radio { display: inline-flex; align-items: center; gap: 6px; margin: 0; color: var(--text-primary); font-size: 13px; cursor: pointer; }
  .radio input { width: 14px; height: 14px; accent-color: var(--accent); }
  .radio.disabled { opacity: 0.5; }
  .inline-label { margin: 0; }
  .single-select { width: auto; min-width: 200px; padding: 4px 8px; }
  .style-select { width: auto; padding: 4px 8px; }
  .mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px; }
  .output { resize: vertical; white-space: pre-wrap; overflow-wrap: anywhere; background: var(--bg-primary); }
  .hint { margin-top: 6px; color: var(--text-muted); font-size: 12px; }
  .icon-btn { display: inline-flex; align-items: center; gap: 6px; }
  .error-banner, .ok-banner { padding: 10px 12px; border-radius: var(--radius); margin: 10px 0; font-size: 12px; word-break: break-all; }
  .error-banner { background: rgba(239, 68, 68, 0.1); border: 1px solid var(--error); color: var(--error); }
  .ok-banner { background: rgba(34, 197, 94, 0.1); border: 1px solid var(--success); color: var(--success); }
  code { background: var(--bg-primary); padding: 1px 4px; border-radius: 4px; }
</style>
