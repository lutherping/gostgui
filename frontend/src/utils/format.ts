export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let val = bytes
  let idx = 0
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024
    idx++
  }
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(2)} ${units[idx]}`
}

export function formatSpeed(bytesPerSec: number): string {
  return `${formatBytes(bytesPerSec)}/s`
}

export function formatDuration(seconds: number): string {
  if (!seconds || seconds <= 0) return '00:00:00'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(h)}:${pad(m)}:${pad(s)}`
}

export function formatDateTime(iso?: string | null): string {
  if (!iso) return '未测试'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function formatProtocolLabel(proto: string, connector?: string, dialer?: string): string {
  const p = (proto || '').toLowerCase()
  if (p === 'custom' && connector) {
    return dialer && dialer !== 'tcp' && dialer !== connector
      ? `${connector.toUpperCase()}+${dialer.toUpperCase()}`
      : connector.toUpperCase()
  }
  switch (p) {
    case 'socks5':
      return dialer && dialer !== 'tcp' ? `SOCKS5+${dialer.toUpperCase()}` : 'SOCKS5'
    case 'socks4':
      return 'SOCKS4'
    case 'http':
      return dialer && dialer !== 'tcp' ? `HTTP+${dialer.toUpperCase()}` : 'HTTP'
    case 'https':
      return 'HTTPS'
    case 'http2':
      return 'HTTP/2'
    case 'ss':
      return dialer && dialer !== 'tcp' ? `SS+${dialer.toUpperCase()}` : 'Shadowsocks'
    case 'ssu':
      return 'SS-UDP'
    case 'relay':
      return dialer && dialer !== 'tls' && dialer !== '' ? `RELAY+${dialer.toUpperCase()}` : 'RELAY'
    case 'ssh':
      return 'SSH'
    case 'sni':
      return 'SNI'
    case 'tunnel':
      return 'TUNNEL'
    case 'masque':
      return 'MASQUE'
    case 'forward':
      return 'FORWARD'
    case 'direct':
      return 'DIRECT'
    default:
      return (proto || '').toUpperCase()
  }
}

export function protocolTagColor(proto: string): string {
  switch ((proto || '').toLowerCase()) {
    case 'socks5':
    case 'socks4':
      return '#3b82f6'
    case 'http':
    case 'http2':
      return '#10b981'
    case 'https':
    case 'sni':
      return '#06b6d4'
    case 'ss':
    case 'ssu':
      return '#f59e0b'
    case 'relay':
    case 'tunnel':
      return '#ec4899'
    case 'ssh':
      return '#a855f7'
    case 'custom':
      return '#8b5cf6'
    default:
      return '#64748b'
  }
}

export function latencyClass(ms: number, status?: string): string {
  if (status === 'failed') return 'latency-danger'
  if (!ms || ms <= 0) return 'latency-muted'
  if (ms < 180) return 'latency-good'
  if (ms < 450) return 'latency-warn'
  return 'latency-danger'
}

export function randomPassword(len = 14): string {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789'
  let out = ''
  const arr = new Uint8Array(len)
  crypto.getRandomValues(arr)
  for (let i = 0; i < len; i++) {
    out += chars[arr[i] % chars.length]
  }
  return out
}
