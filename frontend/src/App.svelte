<script>
  import Dashboard from './components/Dashboard.svelte';
  import StorageAudit from './components/StorageAudit.svelte';
  import Logs from './components/Logs.svelte';

  let currentView = 'dashboard';

  function navigate(view) {
    currentView = view;
  }
</script>

<div class="app-container">
  <!-- Sidebar -->
  <aside class="sidebar">
    <div class="logo">
      <h1>DevDumbieWall</h1>
      <p>Performance Monitor</p>
    </div>

    <nav class="nav-menu">
      <div
        class="nav-item {currentView === 'dashboard' ? 'active' : ''}"
        on:click={() => navigate('dashboard')}
      >
        <span class="icon">📊</span>
        <span>Dashboard</span>
      </div>

      <div
        class="nav-item {currentView === 'storage' ? 'active' : ''}"
        on:click={() => navigate('storage')}
      >
        <span class="icon">💾</span>
        <span>Storage Audit</span>
      </div>

      <div
        class="nav-item {currentView === 'logs' ? 'active' : ''}"
        on:click={() => navigate('logs')}
      >
        <span class="icon">📝</span>
        <span>Logs</span>
      </div>
    </nav>
  </aside>

  <!-- Main Content -->
  <main class="main-content">
    {#if currentView === 'dashboard'}
      <Dashboard />
    {:else if currentView === 'storage'}
      <StorageAudit />
    {:else if currentView === 'logs'}
      <Logs />
    {/if}
  </main>
</div>

<style>
  /* Component-specific styles can go here */
</style>
