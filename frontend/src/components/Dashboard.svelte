<script>
  import { onMount, onDestroy } from 'svelte';
  import { GetSystemMetrics, GetTopProcesses, GetDriveInfo, GetPlatformInfo } from '../../wailsjs/go/main/App';
  import LineChart from './charts/LineChart.svelte';

  let metrics = null;
  let processes = [];
  let drives = [];
  let platformInfo = {};
  let metricsHistory = [];
  let updateInterval;

  const maxHistoryPoints = 30;

  onMount(async () => {
    await loadData();
    updateInterval = setInterval(loadData, 2000); // Update every 2 seconds
  });

  onDestroy(() => {
    if (updateInterval) {
      clearInterval(updateInterval);
    }
  });

  async function loadData() {
    try {
      // Get current metrics
      metrics = await GetSystemMetrics();

      // Add to history
      if (metrics) {
        metricsHistory = [...metricsHistory, {
          timestamp: new Date(metrics.timestamp),
          cpu: metrics.cpuUsage,
          ram: metrics.ramUsage,
          diskRead: metrics.diskReadMBps,
          diskWrite: metrics.diskWriteMBps,
          netSent: metrics.netSentMBps,
          netRecv: metrics.netRecvMBps,
        }];

        // Keep only last N points
        if (metricsHistory.length > maxHistoryPoints) {
          metricsHistory = metricsHistory.slice(-maxHistoryPoints);
        }
      }

      // Get top processes
      processes = await GetTopProcesses(10, 'cpu');

      // Get drive info (only once or less frequently)
      if (drives.length === 0) {
        drives = await GetDriveInfo();
      }

      // Get platform info (only once)
      if (Object.keys(platformInfo).length === 0) {
        platformInfo = await GetPlatformInfo();
      }
    } catch (error) {
      console.error('Error loading data:', error);
    }
  }

  function formatBytes(bytes, decimals = 2) {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
  }

  function formatUptime(seconds) {
    const days = Math.floor(seconds / 86400);
    const hours = Math.floor((seconds % 86400) / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);

    if (days > 0) return `${days}d ${hours}h ${minutes}m`;
    if (hours > 0) return `${hours}h ${minutes}m`;
    return `${minutes}m`;
  }

  function getStatusBadge(usage) {
    if (usage > 90) return 'badge-danger';
    if (usage > 70) return 'badge-warning';
    return 'badge-success';
  }

  // Prepare chart data
  $: cpuChartData = metricsHistory.map(m => m.cpu);
  $: ramChartData = metricsHistory.map(m => m.ram);
  $: diskChartData = {
    read: metricsHistory.map(m => m.diskRead),
    write: metricsHistory.map(m => m.diskWrite),
  };
  $: netChartData = {
    sent: metricsHistory.map(m => m.netSent),
    recv: metricsHistory.map(m => m.netRecv),
  };
  $: chartLabels = metricsHistory.map((_, i) => i.toString());
</script>

<header class="header">
  <div>
    <h2>Performance Dashboard</h2>
    <p style="font-size: 12px; color: var(--text-secondary); margin-top: 4px;">
      {platformInfo.os || 'Loading...'} • {platformInfo.hostname || ''}
    </p>
  </div>
  <div class="header-actions">
    <button class="btn btn-secondary" on:click={loadData}>Refresh</button>
  </div>
</header>

<div class="content-area">
  <!-- System Metrics Stats -->
  <div class="grid grid-4">
    <div class="stat-card">
      <div class="stat-label">CPU Usage</div>
      <div class="stat-value">
        {metrics?.cpuUsage?.toFixed(1) || 0}<span class="stat-unit">%</span>
      </div>
      <div class="progress-bar">
        <div class="progress-fill" style="width: {metrics?.cpuUsage || 0}%"></div>
      </div>
      <span class="badge {getStatusBadge(metrics?.cpuUsage || 0)}" style="margin-top: 10px;">
        {metrics?.cpuUsage > 90 ? 'High' : metrics?.cpuUsage > 70 ? 'Medium' : 'Normal'}
      </span>
    </div>

    <div class="stat-card">
      <div class="stat-label">RAM Usage</div>
      <div class="stat-value">
        {metrics?.ramUsage?.toFixed(1) || 0}<span class="stat-unit">%</span>
      </div>
      <div style="font-size: 12px; color: var(--text-secondary); margin-top: 5px;">
        {metrics?.ramUsedGB?.toFixed(2) || 0} / {metrics?.ramTotalGB?.toFixed(2) || 0} GB
      </div>
      <div class="progress-bar">
        <div class="progress-fill" style="width: {metrics?.ramUsage || 0}%"></div>
      </div>
    </div>

    <div class="stat-card">
      <div class="stat-label">Disk I/O</div>
      <div class="stat-value">
        {((metrics?.diskReadMBps || 0) + (metrics?.diskWriteMBps || 0)).toFixed(2)}<span class="stat-unit">MB/s</span>
      </div>
      <div style="font-size: 12px; color: var(--text-secondary); margin-top: 5px;">
        ↓ {metrics?.diskReadMBps?.toFixed(2) || 0} MB/s • ↑ {metrics?.diskWriteMBps?.toFixed(2) || 0} MB/s
      </div>
    </div>

    <div class="stat-card">
      <div class="stat-label">Network I/O</div>
      <div class="stat-value">
        {((metrics?.netSentMBps || 0) + (metrics?.netRecvMBps || 0)).toFixed(2)}<span class="stat-unit">MB/s</span>
      </div>
      <div style="font-size: 12px; color: var(--text-secondary); margin-top: 5px;">
        ↓ {metrics?.netRecvMBps?.toFixed(2) || 0} MB/s • ↑ {metrics?.netSentMBps?.toFixed(2) || 0} MB/s
      </div>
    </div>
  </div>

  <!-- Charts -->
  <div class="grid grid-2" style="margin-top: 20px;">
    <div class="card">
      <div class="card-header">
        <div>
          <div class="card-title">CPU Usage History</div>
          <div class="card-subtitle">Last {maxHistoryPoints} samples</div>
        </div>
      </div>
      <LineChart
        data={cpuChartData}
        labels={chartLabels}
        color="#4a9eff"
        label="CPU %"
        max={100}
      />
    </div>

    <div class="card">
      <div class="card-header">
        <div>
          <div class="card-title">RAM Usage History</div>
          <div class="card-subtitle">Last {maxHistoryPoints} samples</div>
        </div>
      </div>
      <LineChart
        data={ramChartData}
        labels={chartLabels}
        color="#50fa7b"
        label="RAM %"
        max={100}
      />
    </div>
  </div>

  <!-- Processes and Drives -->
  <div class="grid grid-2" style="margin-top: 20px;">
    <!-- Top Processes -->
    <div class="card">
      <div class="card-header">
        <div class="card-title">Top Processes by CPU</div>
      </div>
      <div class="table-container">
        <table>
          <thead>
            <tr>
              <th>PID</th>
              <th>Name</th>
              <th>CPU %</th>
              <th>Memory</th>
            </tr>
          </thead>
          <tbody>
            {#each processes.slice(0, 10) as process}
              <tr>
                <td>{process.pid}</td>
                <td style="max-width: 200px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
                  {process.name}
                </td>
                <td>
                  <span class="badge {getStatusBadge(process.cpuPercent)}">
                    {process.cpuPercent.toFixed(1)}%
                  </span>
                </td>
                <td>{process.memoryMB.toFixed(0)} MB</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>

    <!-- Drives -->
    <div class="card">
      <div class="card-header">
        <div class="card-title">Storage Drives</div>
      </div>
      {#each drives as drive}
        <div style="margin-bottom: 20px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
            <div>
              <strong>{drive.path}</strong>
              <span style="color: var(--text-secondary); font-size: 12px; margin-left: 10px;">
                {drive.fstype}
              </span>
            </div>
            <span class="badge {getStatusBadge(drive.usedPercent)}">
              {drive.usedPercent.toFixed(1)}%
            </span>
          </div>
          <div class="progress-bar">
            <div class="progress-fill" style="width: {drive.usedPercent}%"></div>
          </div>
          <div style="font-size: 12px; color: var(--text-secondary); margin-top: 5px;">
            {drive.usedGB.toFixed(2)} GB / {drive.totalGB.toFixed(2)} GB used • {drive.freeGB.toFixed(2)} GB free
          </div>
        </div>
      {/each}
    </div>
  </div>

  <!-- System Info -->
  <div class="card" style="margin-top: 20px;">
    <div class="card-header">
      <div class="card-title">System Information</div>
    </div>
    <div class="grid grid-4">
      <div>
        <div style="font-size: 12px; color: var(--text-secondary);">Platform</div>
        <div style="font-weight: 600; margin-top: 5px;">{platformInfo.platform || 'N/A'}</div>
      </div>
      <div>
        <div style="font-size: 12px; color: var(--text-secondary);">Architecture</div>
        <div style="font-weight: 600; margin-top: 5px;">{platformInfo.arch || 'N/A'}</div>
      </div>
      <div>
        <div style="font-size: 12px; color: var(--text-secondary);">Kernel Version</div>
        <div style="font-weight: 600; margin-top: 5px;">{platformInfo.kernelVersion || 'N/A'}</div>
      </div>
      <div>
        <div style="font-size: 12px; color: var(--text-secondary);">Uptime</div>
        <div style="font-weight: 600; margin-top: 5px;">{formatUptime(metrics?.uptime || 0)}</div>
      </div>
    </div>
  </div>
</div>
