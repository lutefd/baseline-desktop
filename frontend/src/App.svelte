<script lang="ts">
  import { onMount } from 'svelte';
  import AppBackground from '$lib/components/primitives/AppBackground.svelte';
  import SyncStatus from '$lib/components/primitives/SyncStatus.svelte';
  import { Toaster } from '$lib/components/ui/sonner';
  import {
    BACKGROUND_SYNC_INTERVAL_MS,
    bootstrap,
    loading,
    offline,
    refreshForRoute,
    settingsReady
  } from '$lib/state/app';
  import { navigate, route, type Route } from '$lib/utils/router';
  import Correlations from '$routes/Correlations.svelte';
  import Dashboard from '$routes/Dashboard.svelte';
  import DeepAnalysis from '$routes/DeepAnalysis.svelte';
  import OpponentDetail from '$routes/OpponentDetail.svelte';
  import Opponents from '$routes/Opponents.svelte';
  import SessionDetail from '$routes/SessionDetail.svelte';
  import Sessions from '$routes/Sessions.svelte';
  import Settings from '$routes/Settings.svelte';
  import Trends from '$routes/Trends.svelte';

  const nav: Array<{ label: string; route: Route }> = [
    { label: 'Dashboard', route: 'dashboard' },
    { label: 'Sessions', route: 'sessions' },
    { label: 'Trends', route: 'trends' },
    { label: 'Correlations', route: 'correlations' },
    { label: 'Analytics', route: 'deep-analysis' },
    { label: 'Opponents', route: 'opponents' },
  ];

  const subRoutes: Route[] = ['opponent-detail', 'session-detail'];

  $: activeNav = subRoutes.includes($route)
    ? ($route === 'opponent-detail' ? 'opponents' : 'sessions')
    : $route;

  let lastRoute: Route | null = null;

  $: if ($route !== lastRoute) {
    lastRoute = $route;
    if ($settingsReady) {
      void refreshForRoute($route, { force: true });
    }
  }

  onMount(() => {
    void bootstrap();

    const id = window.setInterval(() => {
      if (!$settingsReady) return;
      void refreshForRoute($route);
    }, BACKGROUND_SYNC_INTERVAL_MS);

    return () => window.clearInterval(id);
  });
</script>

<AppBackground />
<Toaster richColors position="top-right" />

<div class="app-shell">
  <aside class="sidebar">
    <div class="traffic-lights-zone"></div>
    <div class="sidebar-header">
      <span class="wordmark">Baseline</span>
    </div>

    <nav class="sidebar-nav">
      {#each nav as item}
        <button
          class="nav-item"
          class:active={activeNav === item.route}
          onclick={() => navigate(item.route)}
        >
          {item.label}
        </button>
      {/each}
    </nav>

    <div class="sidebar-footer">
      <button
        class="nav-item"
        class:active={activeNav === 'settings'}
        onclick={() => navigate('settings')}
      >
        Settings
      </button>
      {#if $offline}
        <div class="mt-3 px-2">
          <SyncStatus state="failure" pendingCount={0} />
        </div>
      {/if}
    </div>
  </aside>

  <main class="content-area">
    {#if !$settingsReady && !$loading && $route !== 'settings'}
      <Settings />
    {:else}
      {#if $route === 'dashboard'}
        <Dashboard />
      {:else if $route === 'sessions'}
        <Sessions />
      {:else if $route === 'session-detail'}
        <SessionDetail />
      {:else if $route === 'trends'}
        <Trends />
      {:else if $route === 'correlations'}
        <Correlations />
      {:else if $route === 'deep-analysis'}
        <DeepAnalysis />
      {:else if $route === 'opponents'}
        <Opponents />
      {:else if $route === 'opponent-detail'}
        <OpponentDetail />
      {:else}
        <Settings />
      {/if}
    {/if}
  </main>
</div>

<style>
  .app-shell {
    display: flex;
    height: 100vh;
    overflow: hidden;
  }

  .sidebar {
    width: 196px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    padding: 0 10px 14px;
    border-right: 1px solid rgba(255, 255, 255, 0.6);
    background: rgba(240, 242, 246, 0.48);
    backdrop-filter: blur(18px);
    -webkit-backdrop-filter: blur(18px);
    --wails-draggable: drag;
    user-select: none;
  }

  .traffic-lights-zone {
    height: 38px;
    flex-shrink: 0;
  }

  .sidebar-header {
    padding: 6px 12px 16px;
    border-bottom: 1px solid rgba(36, 36, 36, 0.07);
    margin-bottom: 6px;
  }

  .wordmark {
    font-size: 15px;
    font-weight: 720;
    letter-spacing: -0.3px;
    color: var(--text-primary);
  }

  .sidebar-nav {
    display: flex;
    flex-direction: column;
    gap: 1px;
    flex: 1;
  }

  .sidebar-footer {
    display: flex;
    flex-direction: column;
    gap: 1px;
    padding-top: 6px;
    border-top: 1px solid rgba(36, 36, 36, 0.07);
    margin-top: 6px;
  }

  .nav-item {
    appearance: none;
    border: none;
    background: transparent;
    width: 100%;
    text-align: left;
    padding: 8px 12px;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    color: var(--text-secondary);
    cursor: pointer;
    transition: background 100ms ease, color 100ms ease;
    --wails-draggable: no-drag;
  }

  .nav-item:hover:not(.active) {
    background: rgba(64, 68, 78, 0.07);
    color: var(--text-primary);
  }

  .nav-item.active {
    background: var(--brand);
    color: #f5f2ec;
    font-weight: 600;
  }

  .content-area {
    flex: 1;
    overflow-y: auto;
    min-width: 0;
  }
</style>
