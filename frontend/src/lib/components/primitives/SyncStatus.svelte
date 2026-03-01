<script lang="ts">
  import { CloudAlert, CloudOff } from 'lucide-svelte';

  type SyncState = 'ok' | 'pending' | 'failure';
  export let state: SyncState = 'ok';
  export let pendingCount = 0;

  $: label = state === 'pending' ? 'Sync pending' : state === 'failure' ? 'Sync failed' : 'Synced';
</script>

<div class={`sync ${state}`}>
  {#if state === 'failure'}
    <CloudOff size={16} />
  {:else if state === 'pending'}
    <CloudAlert size={16} />
  {/if}
  <span>{label}</span>
  {#if pendingCount > 0}
    <span class="badge">{pendingCount}</span>
  {/if}
</div>

<style>
  .sync {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 7px 12px;
    border-radius: var(--radius-pill);
    font-size: 13px;
    font-weight: 600;
    background: rgba(245, 243, 239, 0.82);
    border: 1px solid rgba(36, 36, 36, 0.14);
    transition: opacity 180ms ease, transform 180ms ease;
    color: var(--text-primary);
  }

  .sync.pending {
    color: #7a6025;
  }

  .sync.failure {
    color: #8b303d;
  }

  .badge {
    min-width: 18px;
    text-align: center;
    border-radius: var(--radius-pill);
    background: var(--brand-soft);
    color: var(--brand);
    padding: 1px 5px;
  }
</style>
