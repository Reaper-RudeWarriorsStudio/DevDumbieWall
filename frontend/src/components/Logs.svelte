<script>
  import { onMount, onDestroy } from 'svelte';
  import { GetLogs, GetAllServersStatus, AddLogEntry } from '../../wailsjs/go/main/App';

  let logs = [];
  let servers = [];
  let filterLevel = 'all';
  let filterSource = 'all';
  let updateInterval;

  onMount(async () => {
    await loadData();
    updateInterval = setInterval(loadData, 3000); // Update every 3 seconds
  });

  onDestroy(() => {
    if (updateInterval) {
      clearInterval(updateInterval);
    }
  });

  async function loadData() {
    try {
      logs = await GetLogs(100);
      servers = await GetAllServersStatus();

      // Add demo logs if none exist
      if (logs.length === 0) {
        await addDemoLogs();
        logs = await GetLogs(100);
      }
    } catch (error) {
      console.error('Error loading logs:', error);
    }
  }

  async function addDemoLogs() {
    const demoLogs = [
      { source: 'System', level: 'info', message: 'Application started successfully' },
      { source: 'System', level: 'info', message: 'Monitoring services initialized' },
      { source: 'Minecraft Server', level: 'info', message: 'Server started on port 25565' },
      { source: 'Minecraft Server', level: 'warning', message: 'Player join timeout after 30s' },
      { source: 'Web API', level: 'info', message: 'API endpoint /health returned 200 OK' },
      { source: 'CS:GO Server', level: 'error', message: 'Failed to load map de_dust2' },
      { source: 'System', level: 'warning', message: 'CPU usage exceeded 80%' },
    ];

    for (const log of demoLogs) {
      await AddLogEntry(log.source, log.level, log.message);
    }
  }

  function formatTime(timestamp) {
    const date = new Date(timestamp);
    return date.toLocaleTimeString();
  }

  function formatDate(timestamp) {
    const date = new Date(timestamp);
    return date.toLocaleDateString();
  }

  function getLevelBadgeClass(level) {
    switch (level?.toLowerCase()) {
      case 'critical':
      case 'error':
        return 'badge-danger';
      case 'warning':
      case 'warn':
        return 'badge-warning';
      case 'info':
        return 'badge-info';
      default:
        return 'badge-info';
    }
  }

  function getLevelIcon(level) {
    switch (level?.toLowerCase()) {
      case 'critical':
      case 'error':
        return '🔴';
      case 'warning':
      case 'warn':
        return '⚠️';
      case 'info':
        return 'ℹ️';
      default:
        return '📝';
    }
  }

  function getServerStatusBadge(status) {
    switch (status?.toLowerCase()) {
      case 'running':
        return 'badge-success';
      case 'stopped':
        return 'badge-danger';
      case 'error':
        return 'badge-danger';
      default:
        return 'badge-info';
    }
  }

  $: filteredLogs = logs.filter(log => {
    const levelMatch = filterLevel === 'all' || log.level?.toLowerCase() === filterLevel.toLowerCase();
    const sourceMatch = filterSource === 'all' || log.source === filterSource;
    return levelMatch && sourceMatch;
  });

  $: uniqueSources = [...new Set(logs.map(log => log.source))];
  $: errorCount = logs.filter(log => log.level === 'error' || log.level === 'critical').length;
  $: warningCount = logs.filter(log => log.level === 'warning').length;
</script>

<header class="header">
  <div>
    <h2>Logs & Monitoring</h2>
    <p style="font-size: 12px; color: var(--text-secondary); margin-top: 4px;">
      Server logs and application events
    </p>
  </div>
  <div class="header-actions">
    <button class="btn btn-secondary" on:click={loadData}>Refresh</button>
  </div>
</header>

<div class="content-area">
  <!-- Summary Stats -->
  <div class="grid grid-4">
    <div class="stat-card">
      <div class="stat-label">Total Logs</div>
      <div class="stat-value">{logs.length}</div>
    </div>

    <div class="stat-card">
      <div class="stat-label">Errors</div>
      <div class="stat-value" style="color: var(--accent-red);">{errorCount}</div>
    </div>

    <div class="stat-card">
      <div class="stat-label">Warnings</div>
      <div class="stat-value" style="color: var(--accent-yellow);">{warningCount}</div>
    </div>

    <div class="stat-card">
      <div class="stat-label">Active Servers</div>
      <div class="stat-value">{servers.filter(s => s.status === 'running').length}</div>
      <div style="font-size: 12px; color: var(--text-secondary); margin-top: 5px;">
        of {servers.length} total
      </div>
    </div>
  </div>

  <!-- Server Status -->
  <div class="card" style="margin-top: 20px;">
    <div class="card-header">
      <div class="card-title">Monitored Servers</div>
    </div>
    <div class="grid grid-3" style="margin-top: 15px;">
      {#each servers as server}
        <div style="background-color: var(--bg-tertiary); border-radius: 8px; padding: 15px;">
          <div style="display: flex; justify-content: space-between; align-items: start; margin-bottom: 10px;">
            <div>
              <div style="font-weight: 600;">{server.name}</div>
              <div style="font-size: 11px; color: var(--text-secondary); margin-top: 2px;">
                {server.type}
              </div>
            </div>
            <span class="badge {getServerStatusBadge(server.status)}">
              {server.status || 'unknown'}
            </span>
          </div>
          {#if server.errors && server.errors.length > 0}
            <div style="margin-top: 10px; padding: 8px; background-color: rgba(255, 85, 85, 0.1); border-radius: 4px; font-size: 11px; color: var(--accent-red);">
              {server.errors.length} error(s)
            </div>
          {/if}
        </div>
      {/each}

      {#if servers.length === 0}
        <div style="grid-column: 1 / -1; text-align: center; padding: 20px; color: var(--text-secondary);">
          No servers configured for monitoring
        </div>
      {/if}
    </div>
  </div>

  <!-- Log Filters -->
  <div class="card" style="margin-top: 20px;">
    <div style="display: flex; gap: 15px; align-items: center;">
      <div style="flex: 1;">
        <label style="font-size: 12px; color: var(--text-secondary); display: block; margin-bottom: 5px;">
          Filter by Level
        </label>
        <select bind:value={filterLevel} class="filter-select">
          <option value="all">All Levels</option>
          <option value="info">Info</option>
          <option value="warning">Warning</option>
          <option value="error">Error</option>
          <option value="critical">Critical</option>
        </select>
      </div>

      <div style="flex: 1;">
        <label style="font-size: 12px; color: var(--text-secondary); display: block; margin-bottom: 5px;">
          Filter by Source
        </label>
        <select bind:value={filterSource} class="filter-select">
          <option value="all">All Sources</option>
          {#each uniqueSources as source}
            <option value={source}>{source}</option>
          {/each}
        </select>
      </div>

      <div style="flex: 2; display: flex; gap: 10px; align-items: flex-end;">
        <button class="btn btn-secondary" on:click={() => { filterLevel = 'all'; filterSource = 'all'; }}>
          Clear Filters
        </button>
      </div>
    </div>
  </div>

  <!-- Logs Table -->
  <div class="card" style="margin-top: 20px;">
    <div class="card-header">
      <div class="card-title">Log Entries ({filteredLogs.length})</div>
    </div>
    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th style="width: 50px;"></th>
            <th style="width: 100px;">Time</th>
            <th style="width: 150px;">Source</th>
            <th style="width: 100px;">Level</th>
            <th>Message</th>
          </tr>
        </thead>
        <tbody>
          {#each filteredLogs.slice().reverse() as log}
            <tr>
              <td style="text-align: center; font-size: 16px;">
                {getLevelIcon(log.level)}
              </td>
              <td style="font-size: 11px;">
                <div>{formatTime(log.timestamp)}</div>
                <div style="color: var(--text-secondary); font-size: 10px;">{formatDate(log.timestamp)}</div>
              </td>
              <td>
                <span style="font-weight: 600; font-size: 12px;">
                  {log.source}
                </span>
              </td>
              <td>
                <span class="badge {getLevelBadgeClass(log.level)}">
                  {log.level || 'info'}
                </span>
              </td>
              <td>
                <div>{log.message}</div>
                {#if log.details}
                  <div style="font-size: 11px; color: var(--text-secondary); margin-top: 4px;">
                    {log.details}
                  </div>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>

      {#if filteredLogs.length === 0}
        <div style="text-align: center; padding: 40px; color: var(--text-secondary);">
          No logs match the selected filters
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .filter-select {
    width: 100%;
    padding: 8px 12px;
    border-radius: 6px;
    background-color: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    font-size: 13px;
    cursor: pointer;
  }

  .filter-select:focus {
    outline: none;
    border-color: var(--accent-blue);
  }
</style>
