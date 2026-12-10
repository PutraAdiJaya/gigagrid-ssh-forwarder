<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { EventsOn } from '../wailsjs/runtime/runtime';
  import { 
    GetTunnels, GetAllStats, StartTunnel, StopTunnel, 
    DeleteTunnel, GetPortPresets, StartAllTunnels, StopAllTunnels,
    ExportTunnels, SaveExportFile, LoadImportFile, ImportTunnels,
    SetUnsavedChanges, ExitApp, HideToTray, SetCloseAction
  } from '../wailsjs/go/main/App';
  import CloseDialog from './lib/CloseDialog.svelte';
  import ConfirmDialog from './lib/ConfirmDialog.svelte';
  import Toasts from './lib/Toasts.svelte';
  import { toast, toastError, confirmDialog, anyDirty, discardAll } from './lib/ui.svelte';
  import TunnelList from './lib/TunnelList.svelte';
  import TunnelModal from './lib/TunnelModal.svelte';
  import SettingsModal from './lib/SettingsModal.svelte';
  import ImportModal from './lib/ImportModal.svelte';
  import ExportModal from './lib/ExportModal.svelte';
  import type { TunnelProfile, TunnelStats, PortPreset, CloseChoice } from './lib/types';
  import { Settings, Plus, Download, Upload, Play, Square, ChevronDown, TerminalSquare, FileCode, FileJson, Minimize2 } from 'lucide-svelte';

  interface CloseRequest {
    unsaved: boolean;
    action: 'ask' | 'tray' | 'exit';
    trayAvailable: boolean;
  }

  let tunnels: TunnelProfile[] = $state([]);
  let stats: Record<string, TunnelStats> = $state({});
  let presets: PortPreset[] = $state([]);
  let showTunnelModal = $state(false);
  let showSettingsModal = $state(false);
  let editingTunnel: TunnelProfile | null = $state(null);
  let openMenu: 'import' | 'export' | null = $state(null);
  let importMode: 'command' | 'config' | null = $state(null);
  let exportMode: 'command' | 'config' | null = $state(null);
  let exportSingleId: string | null = $state(null);
  let selectedIds: string[] = $state([]);
  let unsubscribe: () => void;
  let unsubscribeClose: () => void;
  let closePrompt = $state<{ trayAvailable: boolean } | null>(null);

  // Tell the backend whether a dialog has unsaved input so that closing the
  // window asks first (see App.beforeClose in app.go).
  let hasUnsaved = $derived(anyDirty());
  $effect(() => {
    SetUnsavedChanges(hasUnsaved).catch(() => {});
  });

  onMount(async () => {
    await loadData();
    
    unsubscribe = EventsOn('stats:update', (data: Record<string, TunnelStats>) => {
      stats = data;
    });

    unsubscribeClose = EventsOn('app:close-requested', handleCloseRequest);
  });

  onDestroy(() => {
    if (unsubscribe) unsubscribe();
    if (unsubscribeClose) unsubscribeClose();
  });

  async function loadData() {
    tunnels = (await GetTunnels()) as unknown as TunnelProfile[];
    selectedIds = selectedIds.filter((id) => tunnels.some((t) => t.id === id));
    stats = (await GetAllStats()) as unknown as Record<string, TunnelStats>;
    presets = await GetPortPresets();
  }

  function openAddModal() {
    editingTunnel = null;
    showTunnelModal = true;
  }

  function openEditModal(tunnel: TunnelProfile) {
    editingTunnel = tunnel;
    showTunnelModal = true;
  }

  async function handleTunnelSaved() {
    showTunnelModal = false;
    await loadData();
  }

  async function handleStart(id: string) {
    try {
      await StartTunnel(id);
      toast(`Started "${tunnelName(id)}"`, "info");
    } catch (e) {
      toastError(`Failed to start "${tunnelName(id)}"`, e);
    }
  }

  async function handleStop(id: string) {
    try {
      await StopTunnel(id);
      toast(`Stopped "${tunnelName(id)}"`, 'info');
    } catch (e) {
      toastError(`Failed to stop "${tunnelName(id)}"`, e);
    }
  }

  async function handleDelete(id: string) {
    const name = tunnelName(id);
    const ok = await confirmDialog({
      title: 'Delete tunnel?',
      message: `"${name}" will be removed together with its stored password/passphrase. This cannot be undone.`,
      confirmLabel: 'Delete',
      cancelLabel: 'Cancel',
      danger: true,
    });
    if (!ok) return;
    try {
      await DeleteTunnel(id);
      await loadData();
      toast(`Tunnel "${name}" deleted`);
    } catch (e) {
      toastError('Delete failed', e);
    }
  }

  // Window X button / tray "Quit" (see beforeClose in app_window.go).
  async function handleCloseRequest(req: CloseRequest) {
    if (closePrompt) return;
    if (req.unsaved || anyDirty()) {
      const ok = await confirmDialog({
        title: 'Discard unsaved changes?',
        message: 'A dialog still has unsaved changes. Close it and lose them?',
        confirmLabel: 'Discard',
        cancelLabel: 'Keep editing',
        danger: true,
      });
      if (!ok) return;
      discardAll();
    }
    if (req.action === 'exit') return exitApp();
    if (req.action === 'tray') return minimizeToTray();
    closePrompt = { trayAvailable: req.trayAvailable };
  }

  async function handleCloseChoice(choice: CloseChoice, remember: boolean) {
    closePrompt = null;
    if (choice === 'cancel') return;
    if (remember) {
      try {
        await SetCloseAction(choice);
      } catch (e) {
        toastError('Could not save your choice', e);
      }
    }
    if (choice === 'exit') await exitApp();
    else await minimizeToTray();
  }

  async function exitApp() {
    try {
      await ExitApp();
    } catch (e) {
      toastError('Exit failed', e);
    }
  }

  async function minimizeToTray() {
    try {
      const inTray = await HideToTray();
      if (!inTray) toast('System tray not available — window minimized instead', 'info');
    } catch (e) {
      toastError('Minimize failed', e);
    }
  }

  function tunnelName(id: string): string {
    return tunnels.find((t) => t.id === id)?.name ?? 'tunnel';
  }

  async function handleStartAll() {
    try {
      await StartAllTunnels();
      toast(`Starting ${tunnels.length} tunnel${tunnels.length === 1 ? '' : 's'}`, 'info');
    } catch (e) {
      toastError('Start all failed', e);
    }
  }

  async function handleStopAll() {
    try {
      await StopAllTunnels();
      toast('All tunnels stopped', 'info');
    } catch (e) {
      toastError('Stop all failed', e);
    }
  }

  async function handleExport() {
    openMenu = null;
    try {
      const data = await ExportTunnels();
      const path = await SaveExportFile(data);
      if (path) toast(`Backup saved to ${path}`);
    } catch (e) {
      toastError('JSON export failed', e);
    }
  }

  async function handleImport() {
    openMenu = null;
    try {
      const data = await LoadImportFile();
      if (data) {
        const before = tunnels.length;
        await ImportTunnels(data);
        await loadData();
        const n = tunnels.length - before;
        toast(`Imported ${n} tunnel${n === 1 ? '' : 's'} from JSON backup`);
      }
    } catch (e) {
      toastError('JSON import failed', e);
    }
  }

  function toggleMenu(menu: 'import' | 'export', e: MouseEvent) {
    e.stopPropagation();
    openMenu = openMenu === menu ? null : menu;
  }

  function openImport(mode: 'command' | 'config') {
    openMenu = null;
    importMode = mode;
  }

  function openExport(mode: 'command' | 'config', singleId: string | null = null) {
    openMenu = null;
    exportSingleId = singleId;
    exportMode = mode;
  }

  function toggleSelect(id: string) {
    selectedIds = selectedIds.includes(id) ? selectedIds.filter((x) => x !== id) : [...selectedIds, id];
  }

  async function handleImported(count: number) {
    importMode = null;
    await loadData();
    toast(`Imported ${count} tunnel${count === 1 ? '' : 's'}`);
  }

  let runningCount = $derived(
    Object.values(stats).filter(s => s.status === 'connected' || s.status === 'connecting').length
  );
</script>

<svelte:window onclick={() => (openMenu = null)} />

<div class="app">
  <header class="header">
    <div class="header-left">
      <h1>SSH Tunnel Manager</h1>
      {#if runningCount > 0}
        <span class="running-badge">{runningCount} active</span>
      {/if}
    </div>
    <div class="header-actions">
      <button class="btn-icon" onclick={handleStartAll} title="Start All">
        <Play size={18} />
      </button>
      <button class="btn-icon" onclick={handleStopAll} title="Stop All">
        <Square size={18} />
      </button>
      <div class="menu-wrap">
        <button class="btn-menu" class:open={openMenu === 'import'} onclick={(e) => toggleMenu('import', e)} title="Import">
          <Upload size={16} /> Import <ChevronDown size={14} />
        </button>
        {#if openMenu === 'import'}
          <div class="menu" role="menu">
            <button role="menuitem" onclick={() => openImport('command')}><TerminalSquare size={14} /> From SSH command…</button>
            <button role="menuitem" onclick={() => openImport('config')}><FileCode size={14} /> From SSH config…</button>
            <div class="menu-sep"></div>
            <button role="menuitem" onclick={handleImport}><FileJson size={14} /> From JSON backup…</button>
          </div>
        {/if}
      </div>
      <div class="menu-wrap">
        <button class="btn-menu" class:open={openMenu === 'export'} onclick={(e) => toggleMenu('export', e)} title="Export">
          <Download size={16} /> Export{selectedIds.length ? ` (${selectedIds.length})` : ''} <ChevronDown size={14} />
        </button>
        {#if openMenu === 'export'}
          <div class="menu" role="menu">
            <button role="menuitem" onclick={() => openExport('command')} disabled={tunnels.length === 0}><TerminalSquare size={14} /> As SSH command…</button>
            <button role="menuitem" onclick={() => openExport('config')} disabled={tunnels.length === 0}><FileCode size={14} /> As SSH config…</button>
            <div class="menu-sep"></div>
            <button role="menuitem" onclick={handleExport}><FileJson size={14} /> As JSON backup…</button>
          </div>
        {/if}
      </div>
      <button class="btn-icon" onclick={minimizeToTray} title="Minimize to tray">
        <Minimize2 size={18} />
      </button>
      <button class="btn-icon" onclick={() => showSettingsModal = true} title="Settings">
        <Settings size={18} />
      </button>
      <button class="btn-primary" onclick={openAddModal}>
        <Plus size={16} />
        Add Tunnel
      </button>
    </div>
  </header>

  <main class="main">
    <TunnelList 
      {tunnels} 
      {stats} 
      onEdit={openEditModal}
      onStart={handleStart}
      onStop={handleStop}
      onDelete={handleDelete}
      selected={selectedIds}
      onToggleSelect={toggleSelect}
      onExport={(t) => openExport('command', t.id)}
    />
  </main>
</div>

{#if showTunnelModal}
  <TunnelModal 
    tunnel={editingTunnel}
    {presets}
    onClose={() => showTunnelModal = false}
    onSaved={handleTunnelSaved}
  />
{/if}

{#if importMode}
  <ImportModal mode={importMode} onClose={() => (importMode = null)} onImported={handleImported} />
{/if}

{#if exportMode}
  <ExportModal
    mode={exportMode}
    {tunnels}
    {selectedIds}
    singleId={exportSingleId}
    onClose={() => (exportMode = null)}
  />
{/if}

{#if closePrompt}
  <CloseDialog trayAvailable={closePrompt.trayAvailable} {runningCount} onChoose={handleCloseChoice} />
{/if}

<Toasts />
<ConfirmDialog />

{#if showSettingsModal}
  <SettingsModal 
    onClose={() => showSettingsModal = false}
  />
{/if}

<style>
  .app {
    height: 100%;
    display: flex;
    flex-direction: column;
  }

  .header {
    padding: 6px 14px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
    background: var(--bg-secondary);
    -webkit-app-region: drag;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .header h1 {
    font-size: 15px;
    font-weight: 600;
  }

  .running-badge {
    background: rgba(34, 197, 94, 0.2);
    color: var(--success);
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 500;
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 4px;
    -webkit-app-region: no-drag;
  }

  .header-actions .btn-primary {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
  }

  .menu-wrap {
    position: relative;
  }

  .btn-menu {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 5px 8px;
    background: transparent;
    color: var(--text-secondary);
  }

  .btn-menu:hover, .btn-menu.open {
    color: var(--text-primary);
    background: var(--bg-tertiary);
  }

  .menu {
    position: absolute;
    right: 0;
    top: calc(100% + 4px);
    min-width: 210px;
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
    padding: 4px;
    z-index: 50;
  }

  .menu button {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    background: transparent;
    color: var(--text-primary);
    text-align: left;
    border-radius: 6px;
  }

  .menu button:hover:not(:disabled) {
    background: var(--bg-tertiary);
  }

  .menu-sep {
    height: 1px;
    background: var(--border);
    margin: 4px 0;
  }


  .main {
    flex: 1;
    overflow: auto;
    padding: 10px 14px;
  }
</style>
