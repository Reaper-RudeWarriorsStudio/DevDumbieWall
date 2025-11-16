<script>
  import { onMount } from 'svelte';
  import { ScanDrive, GetScanProgress, GetDriveInfo } from '../../wailsjs/go/main/App';
  import TreeMap from './charts/TreeMap.svelte';

  let drives = [];
  let selectedDrive = '';
  let scanResult = null;
  let isScanning = false;
  let scanProgress = null;
  let activeTab = 'overview';

  // Scan options
  let scanOptions = {
    maxDepth: 3,
    findLargeFiles: true,
    largeFileSizeMB: 100,
    findDuplicates: true,
    duplicateMinSizeMB: 10,
  };

  onMount(async () => {
    await loadDrives();
  });

  async function loadDrives() {
    try {
      drives = await GetDriveInfo();
      if (drives.length > 0) {
        selectedDrive = drives[0].path;
      }
    } catch (error) {
      console.error('Error loading drives:', error);
    }
  }

  async function startScan() {
    if (!selectedDrive || isScanning) return;

    isScanning = true;
    scanResult = null;

    try {
      scanResult = await ScanDrive(
        selectedDrive,
        scanOptions.maxDepth,
        scanOptions.findLargeFiles,
        scanOptions.largeFileSizeMB,
        scanOptions.findDuplicates,
        scanOptions.duplicateMinSizeMB
      );
    } catch (error) {
      console.error('Error scanning drive:', error);
      alert('Scan failed: ' + error);
    } finally {
      isScanning = false;
    }
  }

  function formatSize(mb) {
    if (mb < 1) return (mb * 1024).toFixed(2) + ' KB';
    if (mb > 1024) return (mb / 1024).toFixed(2) + ' GB';
    return mb.toFixed(2) + ' MB';
  }

  function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString() + ' ' + date.toLocaleTimeString();
  }

  function getRiskBadgeClass(riskLevel) {
    switch (riskLevel) {
      case 'safe': return 'badge-success';
      case 'caution': return 'badge-warning';
      case 'danger': return 'badge-danger';
      default: return 'badge-info';
    }
  }

  function getSafetyBadgeClass(safetyLevel) {
    switch (safetyLevel) {
      case 'safe': return 'badge-success';
      case 'caution': return 'badge-warning';
      case 'critical': return 'badge-danger';
      default: return 'badge-info';
    }
  }

  $: totalWastedSpace = scanResult?.duplicateGroups?.reduce((sum, group) => sum + group.wastedSpaceMB, 0) || 0;
  $: totalDeletableSpace = scanResult?.categories?.filter(c => c.safeToDelete).reduce((sum, cat) => sum + cat.totalSizeMB, 0) || 0;
</script>

<header class="header">
  <div>
    <h2>Storage Audit</h2>
    <p style="font-size: 12px; color: var(--text-secondary); margin-top: 4px;">
      Analyze disk usage and find files to clean up
    </p>
  </div>
  <div class="header-actions">
    <select bind:value={selectedDrive} style="padding: 8px; border-radius: 6px; background: var(--bg-tertiary); color: var(--text-primary); border: 1px solid var(--border-color); margin-right: 10px;">
      {#each drives as drive}
        <option value={drive.path}>{drive.path} ({drive.usedGB?.toFixed(0)} / {drive.totalGB?.toFixed(0)} GB)</option>
      {/each}
    </select>
    <button class="btn" on:click={startScan} disabled={isScanning}>
      {isScanning ? 'Scanning...' : 'Start Scan'}
    </button>
  </div>
</header>

<div class="content-area">
  {#if isScanning}
    <div class="card">
      <div style="text-align: center; padding: 40px;">
        <div class="spinner"></div>
        <p style="margin-top: 20px; color: var(--text-secondary);">Scanning {selectedDrive}...</p>
      </div>
    </div>
  {:else if scanResult}
    <!-- Summary Stats -->
    <div class="grid grid-4">
      <div class="stat-card">
        <div class="stat-label">Files Scanned</div>
        <div class="stat-value">{scanResult.filesScanned?.toLocaleString() || 0}</div>
      </div>

      <div class="stat-card">
        <div class="stat-label">Total Size</div>
        <div class="stat-value">
          {scanResult.totalScannedGB?.toFixed(2) || 0}<span class="stat-unit">GB</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-label">Duplicate Waste</div>
        <div class="stat-value">
          {formatSize(totalWastedSpace)}
        </div>
        <span class="badge badge-warning" style="margin-top: 10px;">
          {scanResult.duplicateGroups?.length || 0} groups
        </span>
      </div>

      <div class="stat-card">
        <div class="stat-label">Deletable Files</div>
        <div class="stat-value">
          {formatSize(totalDeletableSpace)}
        </div>
        <span class="badge badge-info" style="margin-top: 10px;">
          Safe to remove
        </span>
      </div>
    </div>

    <!-- Tabs -->
    <div style="margin-top: 30px; border-bottom: 1px solid var(--border-color); display: flex; gap: 20px;">
      <button
        class="tab-btn {activeTab === 'overview' ? 'active' : ''}"
        on:click={() => activeTab = 'overview'}
      >
        Overview
      </button>
      <button
        class="tab-btn {activeTab === 'large' ? 'active' : ''}"
        on:click={() => activeTab = 'large'}
      >
        Large Files
      </button>
      <button
        class="tab-btn {activeTab === 'duplicates' ? 'active' : ''}"
        on:click={() => activeTab = 'duplicates'}
      >
        Duplicates ({scanResult.duplicateGroups?.length || 0})
      </button>
      <button
        class="tab-btn {activeTab === 'categories' ? 'active' : ''}"
        on:click={() => activeTab = 'categories'}
      >
        File Categories
      </button>
    </div>

    <!-- Tab Content -->
    <div style="margin-top: 20px;">
      {#if activeTab === 'overview'}
        <!-- Top Directories -->
        <div class="card">
          <div class="card-header">
            <div class="card-title">Top Directories by Size</div>
          </div>
          <TreeMap directories={scanResult.topDirectories || []} />
        </div>

        <div class="card" style="margin-top: 20px;">
          <div class="card-header">
            <div class="card-title">Directory Tree</div>
          </div>
          <div class="table-container">
            <table>
              <thead>
                <tr>
                  <th>Path</th>
                  <th>Size</th>
                  <th>Files</th>
                  <th>Safety</th>
                </tr>
              </thead>
              <tbody>
                {#each (scanResult.topDirectories || []).slice(0, 20) as dir}
                  <tr>
                    <td style="max-width: 400px; overflow: hidden; text-overflow: ellipsis;">
                      {dir.path}
                    </td>
                    <td>{formatSize(dir.sizeMB)}</td>
                    <td>{dir.fileCount?.toLocaleString()}</td>
                    <td>
                      <span class="badge {getSafetyBadgeClass(dir.safetyLevel)}">
                        {dir.safetyLevel || 'unknown'}
                      </span>
                      {#if dir.isSystem}
                        <span class="badge badge-danger" style="margin-left: 5px;">System</span>
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        </div>

      {:else if activeTab === 'large'}
        <div class="card">
          <div class="card-header">
            <div class="card-title">Large Files (>{scanOptions.largeFileSizeMB} MB)</div>
          </div>
          <div class="table-container">
            <table>
              <thead>
                <tr>
                  <th>File Name</th>
                  <th>Path</th>
                  <th>Size</th>
                  <th>Modified</th>
                  <th>Type</th>
                </tr>
              </thead>
              <tbody>
                {#each scanResult.largeFiles || [] as file}
                  <tr>
                    <td style="font-weight: 600;">{file.name}</td>
                    <td style="max-width: 300px; overflow: hidden; text-overflow: ellipsis; font-size: 11px; color: var(--text-secondary);">
                      {file.path}
                    </td>
                    <td>{formatSize(file.sizeMB)}</td>
                    <td style="font-size: 11px;">{formatDate(file.modifiedTime)}</td>
                    <td><span class="badge badge-info">{file.extension || 'N/A'}</span></td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        </div>

      {:else if activeTab === 'duplicates'}
        {#each scanResult.duplicateGroups || [] as group}
          <div class="card" style="margin-bottom: 15px;">
            <div class="card-header">
              <div>
                <div class="card-title">{group.count} Duplicate Files</div>
                <div class="card-subtitle">
                  Total: {formatSize(group.totalSizeMB)} • Wasted: {formatSize(group.wastedSpaceMB)}
                </div>
              </div>
              <span class="badge badge-warning">
                Save {formatSize(group.wastedSpaceMB)}
              </span>
            </div>
            <div class="table-container">
              <table>
                <thead>
                  <tr>
                    <th>File Name</th>
                    <th>Path</th>
                    <th>Size</th>
                    <th>Modified</th>
                  </tr>
                </thead>
                <tbody>
                  {#each group.files as file}
                    <tr>
                      <td>{file.name}</td>
                      <td style="max-width: 350px; overflow: hidden; text-overflow: ellipsis; font-size: 11px;">
                        {file.path}
                      </td>
                      <td>{formatSize(file.sizeMB)}</td>
                      <td style="font-size: 11px;">{formatDate(file.modifiedTime)}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          </div>
        {/each}

      {:else if activeTab === 'categories'}
        {#each scanResult.categories || [] as category}
          <div class="card" style="margin-bottom: 15px;">
            <div class="card-header">
              <div>
                <div class="card-title">{category.category}</div>
                <div class="card-subtitle">{category.description}</div>
              </div>
              <div style="display: flex; gap: 10px; align-items: center;">
                <span class="badge {getRiskBadgeClass(category.riskLevel)}">
                  {category.riskLevel}
                </span>
                <span style="font-weight: 600; color: var(--text-primary);">
                  {formatSize(category.totalSizeMB)}
                </span>
              </div>
            </div>
            <div class="table-container">
              <table>
                <thead>
                  <tr>
                    <th>File Name</th>
                    <th>Path</th>
                    <th>Size</th>
                    <th>Modified</th>
                  </tr>
                </thead>
                <tbody>
                  {#each category.files.slice(0, 50) as file}
                    <tr>
                      <td>{file.name}</td>
                      <td style="max-width: 350px; overflow: hidden; text-overflow: ellipsis; font-size: 11px;">
                        {file.path}
                      </td>
                      <td>{formatSize(file.sizeMB)}</td>
                      <td style="font-size: 11px;">{formatDate(file.modifiedTime)}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
            {#if category.files.length > 50}
              <div style="padding: 15px; text-align: center; color: var(--text-secondary); font-size: 12px;">
                Showing 50 of {category.files.length} files
              </div>
            {/if}
          </div>
        {/each}
      {/if}
    </div>

  {:else}
    <div class="card">
      <div style="text-align: center; padding: 60px;">
        <div style="font-size: 48px; margin-bottom: 20px;">💾</div>
        <h3>Select a drive and start scanning</h3>
        <p style="color: var(--text-secondary); margin-top: 10px;">
          Analyze your drives to find large files, duplicates, and files safe to delete
        </p>
        <button class="btn" on:click={startScan} style="margin-top: 20px;">
          Start Scan
        </button>
      </div>
    </div>
  {/if}
</div>

<style>
  .tab-btn {
    background: none;
    border: none;
    padding: 12px 20px;
    color: var(--text-secondary);
    font-weight: 500;
    cursor: pointer;
    border-bottom: 2px solid transparent;
    transition: all 0.2s ease;
  }

  .tab-btn:hover {
    color: var(--text-primary);
  }

  .tab-btn.active {
    color: var(--accent-blue);
    border-bottom-color: var(--accent-blue);
  }
</style>
