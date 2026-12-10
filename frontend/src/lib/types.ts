export interface TunnelProfile {
  id: string;
  name: string;
  sshHost: string;
  sshPort: number;
  sshUser: string;
  authType: 'password' | 'key' | 'agent';
  keyFile?: string;
  jumpHost?: string;
  jumpPort?: number;
  jumpUser?: string;
  forwardType: 'local' | 'remote' | 'dynamic';
  localHost: string;
  localPort: number;
  remoteHost: string;
  remotePort: number;
  autoStart: boolean;
  autoReconnect: boolean;
  lazyConnect: boolean;
  idleTimeout: number;
  keepaliveInterval?: number;
  createdAt?: string;
  updatedAt?: string;
}

export interface TunnelStats {
  id: string;
  status: 'stopped' | 'connecting' | 'connected' | 'error';
  bytesIn: number;
  bytesOut: number;
  activeConnections: number;
  totalConnections: number;
  startedAt?: string;
  lastError?: string;
  lastErrorAt?: string;
  latencyMs: number;
  reconnectCount: number;
  uptimeSeconds: number;
}

export interface PortPreset {
  name: string;
  port: number;
  description: string;
}

export interface AppSettings {
  keepaliveInterval: number;
  minimizeToTray: boolean;
  startMinimized: boolean;
  startOnBoot: boolean;
  closeAction?: 'ask' | 'tray' | 'exit';
}

export interface ImportCandidate {
  key: string;
  source: string;
  profile: TunnelProfile;
  warnings: string[];
  duplicate: boolean;
}

export interface ImportPreview {
  source: string;
  candidates: ImportCandidate[];
  errors: string[];
  warnings: string[];
}

export interface CommandExport {
  names: string[];
  command: string;
  notes: string[];
}

export interface ExportResult {
  text: string;
  count: number;
  path?: string;
  backup?: string;
  aliases: string[];
  commands: CommandExport[];
}

export function describeForward(t: TunnelProfile): string {
  const b = (h: string) => (h.includes(':') ? `[${h}]` : h);
  switch (t.forwardType) {
    case 'dynamic':
      return `SOCKS ${b(t.localHost)}:${t.localPort}`;
    case 'remote':
      return `R ${b(t.remoteHost)}:${t.remotePort} → ${b(t.localHost)}:${t.localPort}`;
    default:
      return `L ${b(t.localHost)}:${t.localPort} → ${b(t.remoteHost)}:${t.remotePort}`;
  }
}

export function describeConnection(t: TunnelProfile): string {
  let s = `${t.sshUser ? t.sshUser + '@' : ''}${t.sshHost}${t.sshPort && t.sshPort !== 22 ? ':' + t.sshPort : ''}`;
  if (t.jumpHost) s += ` via ${t.jumpUser ? t.jumpUser + '@' : ''}${t.jumpHost}${t.jumpPort && t.jumpPort !== 22 ? ':' + t.jumpPort : ''}`;
  return s;
}

export type CloseChoice = 'tray' | 'exit' | 'cancel';
