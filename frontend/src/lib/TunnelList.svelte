<script lang="ts">
  import type { TunnelProfile, TunnelStats } from './types';
  import { Play, Square, Pencil, Trash2, RefreshCw, Server, ArrowRight, ArrowLeft, Globe, Terminal } from 'lucide-svelte';

  interface Props {
    tunnels: TunnelProfile[];
    stats: Record<string, TunnelStats>;
    onEdit: (tunnel: TunnelProfile) => void;
    onStart: (id: string) => void;
    onStop: (id: string) => void;
    onDelete: (id: string) => void;
    selected?: string[];
    onToggleSelect?: (id: string) => void;
    onExport?: (tunnel: TunnelProfile) => void;
  }

  let { tunnels, stats, onEdit, onStart, onStop, onDelete, selected = [], onToggleSelect, onExport }: Props = $props();

  function formatBytes(bytes: number): string {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }

  function formatUptime(seconds: number): string {
    if (seconds === 0) return '-';
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    if (h > 0) return `${h}h ${m}m`;
    if (m > 0) return `${m}m ${s}s`;
    return `${s}s`;
  }

  function getStatusText(status: string): string {
    switch (status) {
      case 'connected': return 'Connected';
      case 'connecting': return 'Connecting...';
      case 'error': return 'Error';
      default: return 'Stopped';
    }
  }

  function getTunnelStats(id: string): TunnelStats {
    return stats[id] || { status: 'stopped', bytesIn: 0, bytesOut: 0, activeConnections: 0, latencyMs: 0, uptimeSeconds: 0, id, totalConnections: 0, reconnectCount: 0 };
  }

  function isRunning(id: string): boolean {
    const s = getTunnelStats(id);
    return s.status === 'connected' || s.status === 'connecting';
  }
</script>

{#if tunnels.length === 0}
  <div class="empty-state">
    <Server size={48} />
    <p>No tunnels yet</p>
    <p class="hint">Click "Add Tunnel" to create your first SSH tunnel</p>
  </div>
{:else}
  <div class="tunnel-grid">
    {#each tunnels as tunnel (tunnel.id)}
      <div class="tunnel-card" class:running={isRunning(tunnel.id)} class:error={getTunnelStats(tunnel.id).status === 'error'}>
        <div class="card-header">
          <div class="card-title">
            {#if onToggleSelect}
              <input
                class="select-box"
                type="checkbox"
                title="Select for export"
                checked={selected.includes(tunnel.id)}
                onchange={() => onToggleSelect?.(tunnel.id)}
              />
            {/if}
            <span class="status-dot status-{getTunnelStats(tunnel.id).status}"></span>
            <h3>{tunnel.name}</h3>
          </div>
          <span class="badge badge-{tunnel.forwardType}">{tunnel.forwardType}</span>
        </div>

        <div class="card-body">
          <div class="forward-info">
            <div class="endpoint">
              <span class="label">Local</span>
              <code>{tunnel.localHost}:{tunnel.localPort}</code>
            </div>
            <span class="arrow-icon">
              {#if tunnel.forwardType === 'local'}
                <ArrowRight size={16} />
              {:else if tunnel.forwardType === 'remote'}
                <ArrowLeft size={16} />
              {:else}
                <Globe size={16} />
              {/if}
            </span>
            <div class="endpoint">
              <span class="label">{tunnel.forwardType === 'dynamic' ? 'SOCKS5' : 'Remote'}</span>
              <code>{tunnel.forwardType === 'dynamic' ? 'Proxy' : `${tunnel.remoteHost}:${tunnel.remotePort}`}</code>
            </div>
          </div>

          <div class="ssh-info">
            <Server size={14} />
            <span>{tunnel.sshUser}@{tunnel.sshHost}:{tunnel.sshPort}</span>
            {#if tunnel.jumpHost}
              <span class="via">via {tunnel.jumpHost}</span>
            {/if}
          </div>

          {#if isRunning(tunnel.id) || getTunnelStats(tunnel.id).status === 'error'}
            <div class="stats-row">
              <div class="stat">
                <span class="stat-label">Status</span>
                <span class="stat-value">{getStatusText(getTunnelStats(tunnel.id).status)}</span>
              </div>
              <div class="stat">
                <span class="stat-label">Uptime</span>
                <span class="stat-value">{formatUptime(getTunnelStats(tunnel.id).uptimeSeconds)}</span>
              </div>
              <div class="stat">
                <span class="stat-label">Connections</span>
                <span class="stat-value">{getTunnelStats(tunnel.id).activeConnections}</span>
              </div>
              <div class="stat">
                <span class="stat-label">Latency</span>
                <span class="stat-value">{getTunnelStats(tunnel.id).latencyMs}ms</span>
              </div>
            </div>
            <div class="stats-row">
              <div class="stat wide">
                <span class="stat-label">Traffic</span>
                <span class="stat-value">↓{formatBytes(getTunnelStats(tunnel.id).bytesIn)} / ↑{formatBytes(getTunnelStats(tunnel.id).bytesOut)}</span>
              </div>
            </div>
            {#if getTunnelStats(tunnel.id).lastError}
              <div class="error-msg">{getTunnelStats(tunnel.id).lastError}</div>
            {/if}
          {/if}
        </div>

        <div class="card-footer">
          <div class="card-actions">
            {#if isRunning(tunnel.id)}
              <button class="btn-icon" onclick={() => onStop(tunnel.id)} title="Stop">
                <Square size={16} />
              </button>
            {:else}
              <button class="btn-icon" onclick={() => onStart(tunnel.id)} title="Start">
                <Play size={16} />
              </button>
            {/if}
            <button class="btn-icon" onclick={() => onEdit(tunnel)} title="Edit">
              <Pencil size={16} />
            </button>
            {#if onExport}
              <button class="btn-icon" onclick={() => onExport?.(tunnel)} title="Export as SSH command">
                <Terminal size={16} />
              </button>
            {/if}
            <button class="btn-icon" onclick={() => onDelete(tunnel.id)} title="Delete" disabled={isRunning(tunnel.id)}>
              <Trash2 size={16} />
            </button>
          </div>
          <div class="card-badges">
            {#if tunnel.autoStart}
              <span class="mini-badge">Auto</span>
            {/if}
            {#if tunnel.autoReconnect}
              <span class="mini-badge"><RefreshCw size={10} /></span>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  </div>
{/if}

<style>
  .select-box {
    width: 14px;
    height: 14px;
    accent-color: var(--accent);
    cursor: pointer;
  }

  .empty-state {
    text-align: center;
    padding: 40px 20px;
  }

  .empty-state p {
    margin-top: 8px;
  }

  .empty-state .hint {
    color: var(--text-muted);
    font-size: 13px;
  }

  .tunnel-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(330px, 1fr));
    gap: 10px;
  }

  .tunnel-card {
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
    transition: border-color 0.2s;
  }

  .tunnel-card:hover {
    border-color: var(--text-muted);
  }

  .tunnel-card.running {
    border-color: var(--success);
  }

  .tunnel-card.error {
    border-color: var(--error);
  }

  .card-header {
    padding: 8px 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
  }

  .card-title {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .card-title h3 {
    font-size: 14px;
    font-weight: 600;
  }

  .card-body {
    padding: 8px 12px;
  }

  .forward-info {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 6px;
  }

  .endpoint {
    flex: 1;
  }

  .endpoint .label {
    display: block;
    font-size: 11px;
    color: var(--text-muted);
    margin-bottom: 2px;
  }

  .endpoint code {
    font-family: 'SF Mono', Monaco, 'Cascadia Code', monospace;
    font-size: 13px;
    color: var(--text-primary);
  }

  .arrow-icon {
    color: var(--text-muted);
    flex-shrink: 0;
    display: flex;
    align-items: center;
  }

  .ssh-info {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--text-secondary);
    padding: 4px 8px;
    background: var(--bg-primary);
    border-radius: 6px;
    margin-bottom: 0;
  }

  .ssh-info .via {
    color: var(--text-muted);
    margin-left: 4px;
  }

  .stats-row {
    display: flex;
    gap: 12px;
    margin-top: 6px;
  }

  .stat {
    flex: 1;
  }

  .stat.wide {
    flex: 2;
  }

  .stat-label {
    display: block;
    font-size: 10px;
    color: var(--text-muted);
    text-transform: uppercase;
    margin-bottom: 2px;
  }

  .stat-value {
    font-size: 13px;
    color: var(--text-primary);
  }

  .error-msg {
    font-size: 12px;
    color: var(--error);
    padding: 6px 8px;
    background: rgba(239, 68, 68, 0.1);
    border-radius: 4px;
    margin-top: 6px;
  }

  .card-footer {
    padding: 4px 10px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid var(--border);
    background: var(--bg-primary);
  }

  .card-actions {
    display: flex;
    gap: 4px;
  }

  .card-badges {
    display: flex;
    gap: 6px;
  }

  .mini-badge {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 6px;
    background: var(--bg-tertiary);
    border-radius: 4px;
    font-size: 10px;
    color: var(--text-secondary);
    text-transform: uppercase;
  }
</style>
