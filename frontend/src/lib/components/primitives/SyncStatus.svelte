<script lang="ts">
  export type SyncState = 'ok' | 'pending' | 'failure';

  export let state: SyncState = 'ok';
  export let pendingCount = 0;

  $: label = state === 'pending' ? 'Sync pending' : state === 'failure' ? 'Sync failed' : 'Synced';
</script>

<div class={`sync ${state}`}>
  <span>{label}</span>
  {#if pendingCount > 0}
    <span class="badge">{pendingCount}</span>
  {/if}
</div>

<style>
  .sync {
    position: fixed;
    top: 18px;
    right: 18px;
    z-index: 20;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    border-radius: var(--radius-pill);
    font-size: 14px;
    font-weight: 600;
    background: rgba(255, 255, 255, 0.8);
    border: 1px solid rgba(18, 38, 63, 0.14);
    transition: opacity 180ms ease, transform 180ms ease;
  }

  .sync.pending {
    color: #995d00;
  }

  .sync.failure {
    color: #9e2334;
  }

  .badge {
    min-width: 20px;
    text-align: center;
    border-radius: var(--radius-pill);
    background: var(--accent-soft);
    color: var(--accent);
    padding: 1px 6px;
  }
</style>
