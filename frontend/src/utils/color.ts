export function getLatencyColor(ms: number): string {
  if (ms < 1) return '#10B981';
  if (ms < 5) return '#34D399';
  if (ms < 10) return '#6EE7B7';
  if (ms < 25) return '#FBBF24';
  if (ms < 50) return '#F59E0B';
  if (ms < 100) return '#F97316';
  if (ms < 200) return '#EF4444';
  return '#DC2626';
}

export function getLatencyColorClass(ms: number): string {
  if (ms < 1) return 'text-emerald-500';
  if (ms < 5) return 'text-emerald-400';
  if (ms < 10) return 'text-emerald-300';
  if (ms < 25) return 'text-amber-400';
  if (ms < 50) return 'text-amber-500';
  if (ms < 100) return 'text-orange-500';
  if (ms < 200) return 'text-red-500';
  return 'text-red-600';
}

export function getHeatmapColor(value: number, max: number): string {
  const ratio = Math.min(value / max, 1);
  
  const colors = [
    { pos: 0, r: 15, g: 118, b: 110 },
    { pos: 0.25, r: 6, g: 182, b: 212 },
    { pos: 0.5, r: 59, g: 130, b: 246 },
    { pos: 0.75, r: 139, g: 92, b: 246 },
    { pos: 1, r: 239, g: 68, b: 68 },
  ];

  let lower = colors[0];
  let upper = colors[colors.length - 1];

  for (let i = 0; i < colors.length - 1; i++) {
    if (ratio >= colors[i].pos && ratio <= colors[i + 1].pos) {
      lower = colors[i];
      upper = colors[i + 1];
      break;
    }
  }

  const range = upper.pos - lower.pos;
  const localRatio = range === 0 ? 0 : (ratio - lower.pos) / range;

  const r = Math.round(lower.r + (upper.r - lower.r) * localRatio);
  const g = Math.round(lower.g + (upper.g - lower.g) * localRatio);
  const b = Math.round(lower.b + (upper.b - lower.b) * localRatio);

  return `rgb(${r}, ${g}, ${b})`;
}

export function getNodeColor(type: string): string {
  switch (type) {
    case 'container':
      return '#06B6D4';
    case 'external':
      return '#6B7280';
    default:
      return '#8B5CF6';
  }
}

export function getProtocolColor(protocol: string): string {
  switch (protocol.toUpperCase()) {
    case 'TCP':
      return '#3B82F6';
    case 'UDP':
      return '#8B5CF6';
    case 'ICMP':
      return '#F59E0B';
    default:
      return '#6B7280';
  }
}

export function getEdgeGradient(latencyMs: number): string {
  const color = getLatencyColor(latencyMs);
  return `url(#gradient-${color.replace('#', '')})`;
}

export function getStatusColor(status: string): string {
  switch (status.toLowerCase()) {
    case 'ok':
    case 'healthy':
    case 'running':
      return '#10B981';
    case 'warning':
    case 'degraded':
      return '#F59E0B';
    case 'error':
    case 'critical':
    case 'stopped':
      return '#EF4444';
    default:
      return '#6B7280';
  }
}
