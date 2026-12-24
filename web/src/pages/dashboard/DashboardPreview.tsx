import { useState } from 'react';
import type { ThemeDashboardSpec } from '@app-types/admin';
import type { ServerViewModel } from './viewModel';
import DashboardLayout from './DashboardLayout';

function sampleNode(
  id: string,
  hostname: string,
  usagePercent: number,
  usedPercent: number,
): ServerViewModel {
  const total = 8 * 2 ** 30;
  const used = Math.round((total * usedPercent) / 100);
  return {
    id,
    hostname,
    observedAt: 'preview',
    searchText: hostname.toLowerCase(),
    isAlive: true,
    uptime: '14d 3h',
    tags: ['Production'],
    system: {
      os: 'linux',
      platform: 'Linux',
      platformVersion: '',
      kernelVersion: '6.8',
      arch: 'amd64',
    },
    cpu: {
      usagePercent,
      load1: 0.67,
      load5: 0.81,
      load15: 0.92,
      modelName: 'AMD EPYC',
      hasDetails: true,
      coresLogical: 4,
    },
    memory: {
      total,
      used,
      usedPercent,
      available: total - used,
      buffers: 0,
      cached: 0,
      swapUsed: 0,
      swapTotal: 0,
    },
    disk: { path: '/', fsType: 'ext4', used: 3 * total, total: 10 * total, usedPercent: 30 },
    network: { rateIn: 1638400, rateOut: 3276800, totalIn: total * 21, totalOut: total * 32 },
    raid: { available: false, showAlert: false },
    diskIo: { deviceName: 'vda', readRate: 126000, writeRate: 234000, readIops: 12, writeIops: 24 },
    connections: { tcpCount: 108, udpCount: 21 },
    processes: { count: 174 },
  };
}
const servers = [
  sampleNode('1', 'Tokyo Edge', 24, 42),
  sampleNode('2', 'Frankfurt DB', 47, 65),
  sampleNode('3', 'London API', 35, 31),
  sampleNode('4', 'Singapore Cache', 18, 79),
];
const groups = [
  { id: 1, name: 'APAC', node_ids: [1, 4] },
  { id: 2, name: 'EU', node_ids: [2, 3] },
];

export default function DashboardPreview({ theme }: { theme: ThemeDashboardSpec }) {
  const [pageID, setPageID] = useState<string | null>(null);
  return (
    <DashboardLayout
      preview
      pageID={pageID}
      onPageChange={setPageID}
      theme={theme}
      serverViews={servers}
      groups={groups}
      canOpenHistory={false}
      canOpenTraffic={false}
      canOpenPVE={false}
    />
  );
}
