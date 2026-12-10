<script lang="ts">
  import type { TunnelProfile, PortPreset } from './types';
  import { CreateTunnel, UpdateTunnel, SelectKeyFile } from '../../wailsjs/go/main/App';
  import { X, FolderOpen } from 'lucide-svelte';
  import { modalGuard, toast } from './ui.svelte';

  interface Props {
    tunnel: TunnelProfile | null;
    presets: PortPreset[];
    onClose: () => void;
    onSaved: () => void;
  }

  let { tunnel, presets, onClose, onSaved }: Props = $props();

  let activeTab = $state('connection');
  let saving = $state(false);
  let error = $state('');

  let name = $state(tunnel?.name || '');
  let sshHost = $state(tunnel?.sshHost || '');
  let sshPort = $state(tunnel?.sshPort || 22);
  let sshUser = $state(tunnel?.sshUser || '');
  let authType = $state(tunnel?.authType || 'key');
  let keyFile = $state(tunnel?.keyFile || '');
  let password = $state('');
  let passphrase = $state('');
  let jumpHost = $state(tunnel?.jumpHost || '');
  let jumpPort = $state(tunnel?.jumpPort || 22);
  let jumpUser = $state(tunnel?.jumpUser || '');
  let forwardType = $state(tunnel?.forwardType || 'local');
  let localHost = $state(tunnel?.localHost || '127.0.0.1');
  let localPort = $state(tunnel?.localPort || 0);
  let remoteHost = $state(tunnel?.remoteHost || '');
  let remotePort = $state(tunnel?.remotePort || 0);
  let autoStart = $state(tunnel?.autoStart || false);
  let autoReconnect = $state(tunnel?.autoReconnect ?? true);
  let lazyConnect = $state(tunnel?.lazyConnect || false);
  let idleTimeout = $state(tunnel?.idleTimeout || 0);
  let keepaliveInterval = $state(tunnel?.keepaliveInterval || 0);

  function snapshot() {
    return JSON.stringify([
      name, sshHost, sshPort, sshUser, authType, keyFile, password, passphrase, jumpHost, jumpPort, jumpUser,
      forwardType, localHost, localPort, remoteHost, remotePort, autoStart, autoReconnect, lazyConnect,
      idleTimeout, keepaliveInterval,
    ]);
  }
  const initialSnapshot = snapshot();
  const guard = modalGuard(() => !saving && snapshot() !== initialSnapshot, () => onClose());

  async function handleSubmit() {
    error = '';
    saving = true;

    try {
      if (!name || !sshHost || !sshUser) {
        throw new Error('Name, SSH host, and user are required');
      }

      if (localPort === 0) {
        throw new Error('Local port is required');
      }

      if (forwardType !== 'dynamic' && (!remoteHost || remotePort === 0)) {
        throw new Error('Remote host and port are required for local/remote forwarding');
      }

      const input = {
        id: tunnel?.id || '',
        name,
        sshHost,
        sshPort,
        sshUser,
        authType,
        keyFile,
        password,
        passphrase,
        jumpHost,
        jumpPort,
        jumpUser,
        forwardType,
        localHost,
        localPort,
        remoteHost,
        remotePort,
        autoStart,
        autoReconnect,
        lazyConnect,
        idleTimeout,
        keepaliveInterval,
      };

      if (tunnel) {
        await UpdateTunnel(input);
        toast(`Tunnel "${name}" updated`);
      } else {
        await CreateTunnel(input);
        toast(`Tunnel "${name}" created`);
      }

      guard.closeNow();
      onSaved();
    } catch (e: any) {
      error = String(e?.message ?? e) || 'Failed to save tunnel';
      toast(`Could not save tunnel: ${error}`, 'error');
    } finally {
      saving = false;
    }
  }

  async function browseKeyFile() {
    const path = await SelectKeyFile();
    if (path) {
      keyFile = path;
    }
  }

  function applyPreset(preset: PortPreset) {
    remotePort = preset.port;
    if (!localPort) {
      localPort = preset.port + 10000;
    }
    if (!name) {
      name = preset.name + ' Tunnel';
    }
  }
</script>

<svelte:window onkeydown={guard.keydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="modal-overlay" onmousedown={guard.overlayMousedown} onclick={guard.overlayClick}>
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="modal" onclick={(e) => e.stopPropagation()}>
    <div class="modal-header">
      <h2>{tunnel ? 'Edit Tunnel' : 'New Tunnel'}</h2>
      <button class="btn-icon" onclick={guard.requestClose} title="Close">
        <X size={18} />
      </button>
    </div>

    <div class="tabs">
      <button class="tab" class:active={activeTab === 'connection'} onclick={() => activeTab = 'connection'}>
        Connection
      </button>
      <button class="tab" class:active={activeTab === 'forwarding'} onclick={() => activeTab = 'forwarding'}>
        Forwarding
      </button>
      <button class="tab" class:active={activeTab === 'options'} onclick={() => activeTab = 'options'}>
        Options
      </button>
    </div>

    <form onsubmit={(e) => { e.preventDefault(); handleSubmit(); }}>
      <div class="modal-body">
        {#if error}
          <div class="error-banner">{error}</div>
        {/if}

        {#if activeTab === 'connection'}
          <div class="form-group">
            <label for="name">Tunnel Name</label>
            <input id="name" type="text" bind:value={name} placeholder="My Database Tunnel" />
          </div>

          <div class="form-row">
            <div class="form-group">
              <label for="sshHost">SSH Host</label>
              <input id="sshHost" type="text" bind:value={sshHost} placeholder="bastion.example.com" />
            </div>
            <div class="form-group">
              <label for="sshPort">SSH Port</label>
              <input id="sshPort" type="number" bind:value={sshPort} />
            </div>
          </div>

          <div class="form-group">
            <label for="sshUser">SSH User</label>
            <input id="sshUser" type="text" bind:value={sshUser} placeholder="ubuntu" />
          </div>

          <div class="form-group">
            <label for="authType">Authentication</label>
            <select id="authType" bind:value={authType}>
              <option value="key">SSH Key</option>
              <option value="password">Password</option>
              <option value="agent">SSH Agent</option>
            </select>
          </div>

          {#if authType === 'key'}
            <div class="form-group">
              <label for="keyFile">Key File</label>
              <div class="input-with-button">
                <input id="keyFile" type="text" bind:value={keyFile} placeholder="~/.ssh/id_rsa" />
                <button type="button" class="btn-secondary" onclick={browseKeyFile}>
                  <FolderOpen size={16} />
                </button>
              </div>
            </div>
            <div class="form-group">
              <label for="passphrase">Key Passphrase (if encrypted)</label>
              <input id="passphrase" type="password" bind:value={passphrase} placeholder="Leave empty if none" />
            </div>
          {/if}

          {#if authType === 'password'}
            <div class="form-group">
              <label for="password">Password</label>
              <input id="password" type="password" bind:value={password} />
            </div>
          {/if}

          <div class="section-title">Jump Host (optional)</div>
          <div class="form-row">
            <div class="form-group">
              <label for="jumpHost">Jump Host</label>
              <input id="jumpHost" type="text" bind:value={jumpHost} placeholder="jump.example.com" />
            </div>
            <div class="form-group">
              <label for="jumpPort">Jump Port</label>
              <input id="jumpPort" type="number" bind:value={jumpPort} />
            </div>
          </div>
          <div class="form-group">
            <label for="jumpUser">Jump User (if different)</label>
            <input id="jumpUser" type="text" bind:value={jumpUser} placeholder="Same as SSH user if empty" />
          </div>
        {/if}

        {#if activeTab === 'forwarding'}
          <div class="form-group">
            <label for="forwardType">Forward Type</label>
            <select id="forwardType" bind:value={forwardType}>
              <option value="local">Local (-L) - Forward local port to remote</option>
              <option value="remote">Remote (-R) - Forward remote port to local</option>
              <option value="dynamic">Dynamic (-D) - SOCKS5 proxy</option>
            </select>
          </div>

          <div class="form-group">
            <span class="form-label">Quick Presets</span>
            <div class="preset-grid">
              {#each presets as preset}
                <button type="button" class="preset-btn" onclick={() => applyPreset(preset)} title={preset.description}>
                  {preset.name}
                  <span class="preset-port">{preset.port}</span>
                </button>
              {/each}
            </div>
          </div>

          <div class="form-row">
            <div class="form-group">
              <label for="localHost">Local Bind Address</label>
              <input id="localHost" type="text" bind:value={localHost} placeholder="127.0.0.1" />
            </div>
            <div class="form-group">
              <label for="localPort">Local Port</label>
              <input id="localPort" type="number" bind:value={localPort} placeholder="15432" />
            </div>
          </div>

          {#if forwardType !== 'dynamic'}
            <div class="form-row">
              <div class="form-group">
                <label for="remoteHost">Remote Host</label>
                <input id="remoteHost" type="text" bind:value={remoteHost} placeholder="db.internal" />
              </div>
              <div class="form-group">
                <label for="remotePort">Remote Port</label>
                <input id="remotePort" type="number" bind:value={remotePort} placeholder="5432" />
              </div>
            </div>
          {/if}
        {/if}

        {#if activeTab === 'options'}
          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="autoStart" type="checkbox" bind:checked={autoStart} />
              <label for="autoStart">Start automatically when app opens</label>
            </div>
          </div>

          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="autoReconnect" type="checkbox" bind:checked={autoReconnect} />
              <label for="autoReconnect">Auto-reconnect on disconnect</label>
            </div>
          </div>

          <div class="form-group">
            <div class="checkbox-wrapper">
              <input id="lazyConnect" type="checkbox" bind:checked={lazyConnect} />
              <label for="lazyConnect">Lazy connect (open SSH only when client connects)</label>
            </div>
          </div>

          <div class="form-group">
            <label for="idleTimeout">Idle Disconnect (minutes, 0 = never)</label>
            <input id="idleTimeout" type="number" bind:value={idleTimeout} min="0" />
          </div>

          <div class="form-group">
            <label for="keepaliveInterval">Keepalive interval (seconds, 0 = use global setting)</label>
            <input id="keepaliveInterval" type="number" bind:value={keepaliveInterval} min="0" />
          </div>
        {/if}
      </div>

      <div class="modal-footer">
        <button type="button" class="btn-secondary" onclick={guard.requestClose}>Cancel</button>
        <button type="submit" class="btn-primary" disabled={saving}>
          {saving ? 'Saving...' : (tunnel ? 'Update' : 'Create')}
        </button>
      </div>
    </form>
  </div>
</div>

<style>
  .error-banner {
    background: rgba(239, 68, 68, 0.1);
    border: 1px solid var(--error);
    color: var(--error);
    padding: 12px;
    border-radius: var(--radius);
    margin-bottom: 16px;
    font-size: 13px;
  }

  .section-title {
    font-size: 12px;
    font-weight: 600;
    color: var(--text-secondary);
    margin: 24px 0 12px;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .input-with-button {
    display: flex;
    gap: 8px;
  }

  .input-with-button input {
    flex: 1;
  }

  .input-with-button button {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    padding: 8px 12px;
  }

  .form-label {
    display: block;
    margin-bottom: 8px;
    color: var(--text-secondary);
    font-size: 12px;
    font-weight: 500;
  }

  .preset-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 8px;
    max-height: 150px;
    overflow-y: auto;
    padding: 4px;
  }

  .preset-btn {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 8px;
    background: var(--bg-primary);
    border: 1px solid var(--border);
    border-radius: 6px;
    font-size: 11px;
    color: var(--text-primary);
    transition: all 0.2s;
  }

  .preset-btn:hover {
    background: var(--bg-tertiary);
    border-color: var(--accent);
  }

  .preset-port {
    font-size: 10px;
    color: var(--text-muted);
    margin-top: 2px;
  }
</style>
