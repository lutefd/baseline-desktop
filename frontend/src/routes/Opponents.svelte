<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { Button } from '$lib/components/ui/button';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { toast } from 'svelte-sonner';
  import type { Opponent } from '$lib/api/dtos';
  import { deleteOpponent, loadOpponent, opponents, opponentsLoading } from '$lib/state/app';
  import { navigate } from '$lib/utils/router';

  let deleteTarget: Opponent | null = null;
  let deleting = false;

  async function openDetail(id: string) {
    await loadOpponent(id);
    navigate('opponent-detail');
  }

  function disambiguator(opponent: { notes?: string | null; dominantHand?: string | null }): string | null {
    if (opponent.notes && opponent.notes.trim() !== '') {
      return opponent.notes;
    }
    if (opponent.dominantHand && opponent.dominantHand.trim() !== '') {
      return `${opponent.dominantHand}y`;
    }
    return null;
  }

  function askDelete(opponent: Opponent, e: Event) {
    e.stopPropagation();
    deleteTarget = opponent;
  }

  async function confirmDelete() {
    if (!deleteTarget || deleting) return;
    deleting = true;
    try {
      const result = await deleteOpponent(deleteTarget);
      if (result.stale) {
        toast.warning('Stale update — refreshed latest opponents.');
      } else {
        toast.success('Opponent deleted');
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Delete failed');
    } finally {
      deleting = false;
      deleteTarget = null;
    }
  }
</script>

<div class="p-7">
  <h1 class="page-title mb-5">Opponents</h1>

  {#if $opponentsLoading && $opponents.length === 0}
    <div class="grid gap-2">
      {#each Array(6) as _}
        <GlassCard className="p-4">
          <div class="flex items-center gap-4">
            <div class="min-w-0 flex-1">
              <Skeleton class="mb-2 h-5 w-36" />
              <Skeleton class="mb-2 h-4 w-28" />
              <Skeleton class="h-4 w-24" />
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <Skeleton class="h-6 w-14 rounded-full" />
              <Skeleton class="h-6 w-16 rounded-full" />
            </div>
          </div>
        </GlassCard>
      {/each}
    </div>
  {:else if $opponents.length === 0}
    <p class="caption text-text-secondary">No opponents found.</p>
  {:else}
    <div class="grid gap-2">
      {#each $opponents as opponent (opponent.id)}
        {@const extra = disambiguator(opponent)}
        <button class="row-btn" onclick={() => openDetail(opponent.id)}>
          <GlassCard className="p-4">
            <div class="flex items-center gap-4">
              <div class="min-w-0 flex-1">
                <p class="body-strong text-text-primary">{opponent.name}</p>
                {#if extra}
                  <p class="caption text-text-secondary">{opponent.name} · {extra}</p>
                {/if}
                <p class="caption mt-0.5 text-text-secondary">
                  {new Date(opponent.updatedAt ?? Date.now()).toLocaleDateString('en-US', {
                    month: 'short',
                    day: 'numeric',
                    year: 'numeric'
                  })}
                </p>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                {#if opponent.dominantHand}
                  <span class="pill">{opponent.dominantHand}</span>
                {/if}
                {#if opponent.playStyle}
                  <span class="pill">{opponent.playStyle}</span>
                {/if}
                <span
                  class="delete-btn"
                  role="button"
                  tabindex="0"
                  onclick={(e) => askDelete(opponent, e)}
                  onkeydown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      askDelete(opponent, e);
                    }
                  }}
                  aria-label={`Delete ${opponent.name}`}
                >
                  Delete
                </span>
                <span class="chevron">›</span>
              </div>
            </div>
          </GlassCard>
        </button>
      {/each}
    </div>
  {/if}

  {#if deleteTarget}
    <div
      class="modal-backdrop"
      role="button"
      tabindex="0"
      aria-label="Close delete confirmation"
      onclick={(e) => {
        if (e.target === e.currentTarget && !deleting) {
          deleteTarget = null;
        }
      }}
      onkeydown={(e) => {
        if ((e.key === 'Enter' || e.key === ' ') && !deleting) {
          e.preventDefault();
          deleteTarget = null;
        }
      }}
    >
      <div
        class="modal-card"
        role="dialog"
        tabindex="-1"
        aria-modal="true"
        aria-label="Confirm delete"
      >
        <h3 class="section-title mb-2">Delete opponent?</h3>
        <p class="caption text-text-secondary">
          This will soft-delete <span class="body-strong text-text-primary">{deleteTarget.name}</span>. Sessions stay intact.
        </p>
        <div class="mt-5 flex justify-end gap-2">
          <Button variant="outline" onclick={() => (deleteTarget = null)} disabled={deleting}>Cancel</Button>
          <Button onclick={confirmDelete} disabled={deleting}>{deleting ? 'Deleting...' : 'Delete'}</Button>
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .delete-btn {
    appearance: none;
    border: 1px solid rgba(160, 40, 40, 0.22);
    background: rgba(200, 60, 60, 0.06);
    color: #a02828;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.01em;
    padding: 5px 10px;
    cursor: pointer;
  }

  .delete-btn:hover {
    background: rgba(200, 60, 60, 0.12);
  }

  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.32);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 40;
    padding: 16px;
  }

  .modal-card {
    width: min(460px, 100%);
    border-radius: 14px;
    border: 1px solid rgba(36, 36, 36, 0.1);
    background: var(--color-card);
    padding: 18px;
    box-shadow: 0 10px 40px rgba(0, 0, 0, 0.18);
  }

  .row-btn {
    appearance: none;
    border: none;
    background: transparent;
    padding: 0;
    width: 100%;
    text-align: left;
    cursor: pointer;
  }

  .pill {
    display: inline-flex;
    align-items: center;
    padding: 3px 10px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
    background: var(--row-surface);
    color: var(--text-secondary);
    border: 1px solid rgba(36, 36, 36, 0.08);
    white-space: nowrap;
  }

  .chevron {
    color: var(--text-secondary);
    font-size: 20px;
    opacity: 0.4;
    line-height: 1;
  }
</style>
