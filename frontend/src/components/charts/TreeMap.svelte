<script>
  export let directories = [];

  function formatSize(mb) {
    if (mb < 1) return (mb * 1024).toFixed(0) + ' KB';
    if (mb > 1024) return (mb / 1024).toFixed(2) + ' GB';
    return mb.toFixed(0) + ' MB';
  }

  function getColor(index) {
    const colors = [
      '#4a9eff',
      '#50fa7b',
      '#bd93f9',
      '#f1fa8c',
      '#ff79c6',
      '#8be9fd',
      '#ff5555',
      '#ffb86c',
    ];
    return colors[index % colors.length];
  }

  function calculatePercentage(size, total) {
    return total > 0 ? (size / total) * 100 : 0;
  }

  $: totalSize = directories.reduce((sum, dir) => sum + (dir.sizeMB || 0), 0);
  $: topDirs = directories.slice(0, 20);
</script>

<div class="treemap-container">
  <div class="treemap">
    {#each topDirs as dir, i}
      {@const percentage = calculatePercentage(dir.sizeMB, totalSize)}
      {#if percentage > 1}
        <div
          class="treemap-item"
          style="
            flex-grow: {dir.sizeMB};
            background-color: {getColor(i)};
            opacity: {0.3 + (percentage / 100) * 0.7};
          "
          title="{dir.path}: {formatSize(dir.sizeMB)}"
        >
          <div class="treemap-content">
            <div class="treemap-label">{dir.name}</div>
            <div class="treemap-size">{formatSize(dir.sizeMB)}</div>
            <div class="treemap-percentage">{percentage.toFixed(1)}%</div>
          </div>
        </div>
      {/if}
    {/each}
  </div>
</div>

<style>
  .treemap-container {
    margin-top: 20px;
    background-color: var(--bg-tertiary);
    border-radius: 8px;
    padding: 10px;
    min-height: 300px;
  }

  .treemap {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    height: 100%;
    min-height: 280px;
  }

  .treemap-item {
    min-width: 80px;
    min-height: 60px;
    border-radius: 6px;
    padding: 10px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    cursor: pointer;
    transition: all 0.2s ease;
    position: relative;
    overflow: hidden;
  }

  .treemap-item:hover {
    transform: scale(1.05);
    z-index: 10;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
  }

  .treemap-content {
    text-align: center;
    color: white;
    text-shadow: 1px 1px 2px rgba(0, 0, 0, 0.5);
  }

  .treemap-label {
    font-size: 11px;
    font-weight: 600;
    margin-bottom: 4px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 100%;
  }

  .treemap-size {
    font-size: 13px;
    font-weight: 700;
  }

  .treemap-percentage {
    font-size: 10px;
    margin-top: 2px;
    opacity: 0.9;
  }
</style>
