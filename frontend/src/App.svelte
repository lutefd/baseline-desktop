<script lang="ts">
  import AppBackground from '$lib/components/primitives/AppBackground.svelte';
  import SyncStatus from '$lib/components/primitives/SyncStatus.svelte';
  import { bootstrap, loading, offline, settingsReady } from '$lib/state/app';
  import { navigate, route, type Route } from '$lib/utils/router';
  import Correlations from '$routes/Correlations.svelte';
  import Dashboard from '$routes/Dashboard.svelte';
  import OpponentDetail from '$routes/OpponentDetail.svelte';
  import Opponents from '$routes/Opponents.svelte';
  import Settings from '$routes/Settings.svelte';
  import Trends from '$routes/Trends.svelte';

  const nav: Array<{ label: string; route: Route }> = [
    { label: 'Dashboard', route: 'dashboard' },
    { label: 'Trends', route: 'trends' },
    { label: 'Correlations', route: 'correlations' },
    { label: 'Opponents', route: 'opponents' },
    { label: 'Settings', route: 'settings' }
  ];

  bootstrap();
</script>

<AppBackground />
<SyncStatus state={$offline ? 'failure' : 'ok'} pendingCount={0} />

<div class="mx-auto max-w-7xl p-5">
  <header class="mb-5 flex flex-wrap items-center justify-between gap-3">
    <h1 class="hero-text text-text-primary">Baseline Desktop</h1>
    <nav class="flex flex-wrap gap-2">
      {#each nav as item}
        <button
          class={`nav-btn ${$route === item.route ? 'active' : ''}`}
          on:click={() => navigate(item.route)}
        >
          {item.label}
        </button>
      {/each}
    </nav>
  </header>

  {#if $loading}
    <p class="caption px-6">Loading...</p>
  {:else if !$settingsReady && $route !== 'settings'}
    <Settings />
  {:else}
    {#if $route === 'dashboard'}
      <Dashboard />
    {:else if $route === 'trends'}
      <Trends />
    {:else if $route === 'correlations'}
      <Correlations />
    {:else if $route === 'opponents'}
      <Opponents />
    {:else if $route === 'opponent-detail'}
      <OpponentDetail />
    {:else}
      <Settings />
    {/if}
  {/if}
</div>

<style>
  .nav-btn {
    border-radius: var(--radius-pill);
    border: 1px solid rgba(18, 38, 63, 0.14);
    padding: 8px 14px;
    background: rgba(255, 255, 255, 0.72);
    color: var(--text-primary);
    font-weight: 600;
    transition: opacity 180ms ease, transform 180ms ease;
  }

  .nav-btn.active {
    border-color: transparent;
    background: var(--accent);
    color: white;
  }
</style>
