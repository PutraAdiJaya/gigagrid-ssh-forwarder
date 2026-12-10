<script lang="ts">
  import { onMount } from 'svelte';
  import {
    ParseSSHCommands, ParseSSHConfigFile, SelectSSHConfigFile, DefaultSSHConfigPath, ImportProfiles,
  } from '../../wailsjs/go/main/App';
  import type { ImportPreview } from './types';
  import { describeForward, describeConnection } from './types';
  import { X, FolderOpen, TerminalSquare, FileCode, AlertTriangle } from 'lucide-svelte';
  import { modalGuard, toast, confirmDiscard } from './ui.svelte';

  interface Props {
    mode: 'command' | 'config';
    onClose: () => void;
    onImported: (count: number) => void;
  }

  let { mode, onClose, onImported }: Props = $props();

  let activeTab = $state<'command' | 'config'>('command');
  let commandText = $state('');
  let configPath = $state('');
  let preview = $state<ImportPreview | null>(null);
  let checked: Record<string, boolean> = $state({});
  let names: Record<string, string> = $state({});
  let busy = $state(false);
  let error = $state('');

  // Unsaved = pasted text or a parsed preview that has not been imported yet.
  const guard = modalGuard(
    () => !busy && (commandText.trim() !== '' || (!!preview && preview.candidates.length > 0)),
    () => onClose(),
  );

  const examplePlaceholder =
    'ssh -N -L 15432:db.internal:5432 -L 6379:redis:6379 -p 2222 -i ~/.ssh/id_ed25519 -J jump@bastion user@host\n' +
    'ssh -N -D 1080 me@proxy.example.com';

  onMount(async () => {
    activeTab = mode;
    try {
      configPath = await DefaultSSHConfigPath();
    } catch {
      configPath = '~/.ssh/config';
    }
  });

  function setPreview(p: ImportPreview) {
    preview = p;
    const c: Record<string, boolean> = {};
    const n: Record<string, string> = {};
    for (const cand of p.candidates) {
      c[cand.key] = !cand.duplicate;
      n[cand.key] = cand.profile.name;
    }
    checked = c;
    names = n;
  }

  function announce() {
    if (!preview) return;
    const n = preview.candidates.length;
    if (n === 0) toast('No importable tunnels found', 'error');
    else toast(`Found ${n} tunnel${n === 1 ? '' : 's'} — review and click Import`, 'info');
  }

  async function switchTab(tab: 'command' | 'config') {
    if (tab === activeTab) return;
    if (preview && preview.candidates.length > 0 && !(await confirmDiscard())) return;
    activeTab = tab;
    preview = null;
    error = '';
  }

  async function parseCommands() {
    error = '';
    busy = true;
    try {
      setPreview((await ParseSSHCommands(commandText)) as unknown as ImportPreview);
      announce();
    } catch (e: any) {
      error = String(e?.message ?? e);
    } finally {
      busy = false;
    }
  }

  async function loadConfig() {
    error = '';
    busy = true;
    try {
      setPreview((await ParseSSHConfigFile(configPath)) as unknown as ImportPreview);
      announce();
    } catch (e: any) {
      preview = null;
      error = String(e?.message ?? e);
      toast(`Could not read config: ${error}`, 'error');
    } finally {
      busy = false;
    }
  }

  async function browseConfig() {
    const path = await SelectSSHConfigFile();
    if (path) {
      configPath = path;
      await loadConfig();
    }
  }

  let selectedCount = $derived(preview ? preview.candidates.filter((c) => checked[c.key]).length : 0);
  let allChecked = $derived(!!preview && preview.candidates.length > 0 && selectedCount === preview.candidates.length);

  function toggleAll() {
    if (!preview) return;
    const v = !allChecked;
    const c: Record<string, boolean> = {};
    for (const cand of preview.candidates) c[cand.key] = v;
    checked = c;
  }

  async function doImport() {
    if (!preview) return;
    busy = true;
    error = '';
    try {
      const profiles = preview.candidates
        .filter((c) => checked[c.key])
        .map((c) => ({ ...c.profile, name: names[c.key] || c.profile.name }));
      const count = await ImportProfiles(profiles as any);
      guard.closeNow();
      onImported(count);
    } catch (e: any) {
      error = String(e?.message ?? e);
      toast(`Import failed: ${error}`, 'error');
    } finally {
      busy = false;
    }
  }
</script>

<svelte:window onkeydown={guard.keydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="modal-overlay" onmousedown={guard.overlayMousedown} onclick={guard.overlayClick}>
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="modal wide" onclick={(e) => e.stopPropagation()}>
    <div class="modal-header">
      <h2>Import tunnels</h2>
      <button class="btn-icon" onclick={guard.requestClose} title="Close"><X size={18} /></button>
    </div>

    <div class="tabs">
      <button class="tab" class:active={activeTab === 'command'} onclick={() => switchTab('command')}>
        <TerminalSquare size={14} /> From SSH command
      </button>
      <button class="tab" class:active={activeTab === 'config'} onclick={() => switchTab('config')}>
        <FileCode size={14} /> From SSH config
      </button>
    </div>

    <div class="modal-body">
      {#if activeTab === 'command'}
        <div class="form-group">
          <label for="sshCommands">Paste one or more <code>ssh</code> commands (one per line, \ continuations allowed)</label>
          <textarea id="sshCommands" class="mono" rows="5" bind:value={commandText} placeholder={examplePlaceholder}></textarea>
          <p class="hint">Supports -L, -R, -D, -p, -i, -J, -l, user@host and -o Port/User/IdentityFile/ProxyJump/ServerAliveInterval. Host aliases are resolved from your SSH config.</p>
        </div>
        <div class="row-actions">
          <button class="btn-primary" onclick={parseCommands} disabled={busy || !commandText.trim()}>Parse</button>
        </div>
      {:else}
        <div class="form-group">
          <label for="configPath">OpenSSH config file</label>
          <div class="input-with-button">
            <input id="configPath" class="mono" type="text" bind:value={configPath} />
            <button class="btn-secondary" onclick={browseConfig} title="Browse"><FolderOpen size={16} /></button>
            <button class="btn-primary" onclick={loadConfig} disabled={busy || !configPath}>Load</button>
          </div>
          <p class="hint">Reads Host blocks with HostName, User, Port, IdentityFile, ProxyJump, Local/Remote/DynamicForward and ServerAliveInterval. Wildcard hosts are skipped.</p>
        </div>
      {/if}

      {#if error}
        <div class="error-banner">{error}</div>
      {/if}

      {#if preview}
        {#if preview.errors.length > 0}
          <div class="error-banner">
            {#each preview.errors as e}<div>{e}</div>{/each}
          </div>
        {/if}
        {#if preview.warnings.length > 0}
          <div class="warn-banner">
            {#each preview.warnings as w}<div>{w}</div>{/each}
          </div>
        {/if}

        {#if preview.candidates.length > 0}
          <div class="preview-header">
            <label class="check-all">
              <input type="checkbox" checked={allChecked} onchange={toggleAll} />
              <span>{selectedCount} of {preview.candidates.length} selected</span>
            </label>
          </div>
          <div class="preview-list">
            {#each preview.candidates as cand (cand.key)}
              <div class="preview-row" class:dim={!checked[cand.key]}>
                <input type="checkbox" class="row-check" bind:checked={checked[cand.key]} />
                <div class="row-main">
                  <div class="row-top">
                    <input class="name-input" type="text" bind:value={names[cand.key]} />
                    <span class="badge badge-{cand.profile.forwardType}">{cand.profile.forwardType}</span>
                    {#if cand.duplicate}<span class="dup-badge">already exists</span>{/if}
                  </div>
                  <div class="row-detail mono">{describeForward(cand.profile)}</div>
                  <div class="row-detail">
                    {describeConnection(cand.profile)}
                    · {cand.profile.authType === 'key' ? `key ${cand.profile.keyFile}` : cand.profile.authType}
                    {#if cand.profile.keepaliveInterval}· keepalive {cand.profile.keepaliveInterval}s{/if}
                    <span class="source">({cand.source})</span>
                  </div>
                  {#each cand.warnings as w}
                    <div class="row-warn"><AlertTriangle size={12} /> {w}</div>
                  {/each}
                </div>
              </div>
            {/each}
          </div>
        {/if}
      {/if}
    </div>

    <div class="modal-footer">
      <button class="btn-secondary" onclick={guard.requestClose}>Cancel</button>
      <button class="btn-primary" onclick={doImport} disabled={busy || selectedCount === 0}>
        Import {selectedCount} tunnel{selectedCount === 1 ? '' : 's'}
      </button>
    </div>
  </div>
</div>

<style>
  .modal.wide { max-width: 760px; }
  .tab { display: inline-flex; align-items: center; gap: 6px; }
  .mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px; }
  textarea { resize: vertical; }
  .hint { margin-top: 6px; color: var(--text-muted); font-size: 12px; }
  .row-actions { display: flex; justify-content: flex-end; margin-bottom: 12px; }
  .input-with-button { display: flex; gap: 8px; }
  .input-with-button input { flex: 1; }
  .input-with-button button { flex-shrink: 0; display: flex; align-items: center; }
  .error-banner, .warn-banner {
    padding: 10px 12px; border-radius: var(--radius); margin-bottom: 12px; font-size: 12px;
  }
  .error-banner { background: rgba(239, 68, 68, 0.1); border: 1px solid var(--error); color: var(--error); }
  .warn-banner { background: rgba(245, 158, 11, 0.1); border: 1px solid var(--warning); color: var(--warning); }
  .preview-header { display: flex; align-items: center; justify-content: space-between; margin: 8px 0; }
  .check-all { display: flex; align-items: center; gap: 8px; margin: 0; cursor: pointer; }
  .check-all input, .row-check { width: 16px; height: 16px; accent-color: var(--accent); flex-shrink: 0; }
  .preview-list {
    border: 1px solid var(--border); border-radius: var(--radius); max-height: 320px; overflow-y: auto;
  }
  .preview-row { display: flex; gap: 12px; padding: 10px 12px; border-bottom: 1px solid var(--border); align-items: flex-start; }
  .preview-row:last-child { border-bottom: none; }
  .preview-row.dim { opacity: 0.55; }
  .row-check { margin-top: 8px; }
  .row-main { flex: 1; min-width: 0; }
  .row-top { display: flex; align-items: center; gap: 8px; }
  .name-input { padding: 4px 8px; font-weight: 600; background: var(--bg-primary); }
  .row-detail { color: var(--text-secondary); font-size: 12px; margin-top: 4px; word-break: break-all; }
  .source { color: var(--text-muted); }
  .row-warn { color: var(--warning); font-size: 11px; margin-top: 4px; display: flex; align-items: center; gap: 4px; }
  .dup-badge { font-size: 11px; color: var(--warning); white-space: nowrap; }
  code { background: var(--bg-primary); padding: 1px 4px; border-radius: 4px; }
</style>
