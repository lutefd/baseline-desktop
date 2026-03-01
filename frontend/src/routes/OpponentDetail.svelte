<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { Textarea } from '$lib/components/ui/textarea';
  import { toast } from 'svelte-sonner';
  import { api } from '$lib/api/client';
  import type { Opponent, SessionDigest } from '$lib/api/dtos';
  import {
    deleteOpponent,
    opponentDetailLoading,
    refreshOpponents,
    selectedOpponent,
    sessions,
    selectedSession
  } from '$lib/state/app';
  import { navigate } from '$lib/utils/router';

  let message = '';
  let saving = false;
  let deleting = false;
  let showDeleteConfirm = false;
  let form: Opponent | null = null;
  let matchHistory: SessionDigest[] = [];

  $: form = $selectedOpponent ? { ...$selectedOpponent.opponent } : null;
  $: matchHistory = $selectedOpponent ? $selectedOpponent.lastMatches : [];
  $: winRate = $selectedOpponent ? Math.round($selectedOpponent.winRate * 100) : null;

  async function save() {
    if (!form) return;
    const base = $selectedOpponent?.opponent;
    if (!base) return;
    saving = true;
    message = '';
    try {
      const payload: Opponent = {
        ...form,
        id: base.id,
        identityKey: base.identityKey,
        createdAt: base.createdAt,
        deletedAt: base.deletedAt
      };
      const result = await api.saveOpponent(payload);
      message = result.ignored > 0 ? 'Conflict — refreshed latest.' : 'Saved.';
      await refreshOpponents();
    } catch (err) {
      message = err instanceof Error ? err.message : 'Save failed';
    } finally {
      saving = false;
    }
  }

  async function confirmDelete() {
    const base = $selectedOpponent?.opponent;
    if (!base || deleting) return;

    deleting = true;
    try {
      const result = await deleteOpponent(base);
      if (result.stale) {
        toast.warning('Stale update — refreshed latest opponents.');
      } else {
        toast.success('Opponent deleted');
      }
      navigate('opponents');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Delete failed');
    } finally {
      deleting = false;
      showDeleteConfirm = false;
    }
  }

  function openMatch(sessionId: string) {
    const found = $sessions.find((s) => s.id === sessionId);
    if (found) {
      selectedSession.set(found);
      navigate('session-detail');
    }
  }

  function formatDate(d: string): string {
    return new Date(d).toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
      year: 'numeric'
    });
  }

  function setLabel(diff: number): string {
    if (diff === 0) return '';
    return diff > 0 ? `+${diff} sets` : `${diff} sets`;
  }

  function composureColor(c: number): string {
    if (c >= 8) return 'text-[#4a8a28]';
    if (c >= 5) return 'text-[#c8932a]';
    return 'text-rose-600';
  }
</script>

<div class="space-y-4 p-7">
  {#if form}
    <!-- ── Edit form ────────────────────────────────────── -->
    <GlassCard className="p-6">
      <div class="mb-5 flex items-start justify-between gap-4">
        <div>
          <p class="card-label mb-1">Editing opponent</p>
          <h1 class="page-title">{form.name}</h1>
        </div>
        {#if winRate !== null}
          <div class="stat-chip">
            <span class="card-label">Win Rate</span>
            <span class="body-strong text-text-primary">{winRate}%</span>
          </div>
        {/if}
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <label class="block">
          <span class="card-label">Name</span>
          <Input bind:value={form.name} class="mt-1.5" />
        </label>
        <label class="block">
          <span class="card-label">Dominant Hand</span>
          <Input bind:value={form.dominantHand} class="mt-1.5" placeholder="Right / Left" />
        </label>
      </div>

      <label class="mt-4 block">
        <span class="card-label">Play Style</span>
        <Input bind:value={form.playStyle} class="mt-1.5" placeholder="e.g. Aggressive Baseline" />
      </label>

      <label class="mt-4 block">
        <span class="card-label">Notes</span>
        <Textarea bind:value={form.notes} class="mt-1.5 min-h-[80px]" />
      </label>

      <div class="mt-5 flex items-center gap-4">
        <Button onclick={save} disabled={saving}>Save</Button>
        <Button variant="outline" onclick={() => (showDeleteConfirm = true)} disabled={saving || deleting}>Delete opponent</Button>
        {#if message}
          <p class="caption text-text-secondary">{message}</p>
        {/if}
      </div>
    </GlassCard>

    <!-- ── Match history ───────────────────────────────── -->
    <GlassCard className="p-6">
      <h2 class="section-title mb-4">Match History</h2>

      {#if matchHistory.length === 0}
        <p class="caption text-text-secondary">No matches recorded against this opponent.</p>
      {:else}
        <div class="match-list">
          {#each matchHistory as match (match.id)}
            {@const canOpen = $sessions.some((s) => s.id === match.id)}
            <button
              class="match-row"
              class:clickable={canOpen}
              onclick={() => openMatch(match.id)}
              disabled={!canOpen}
            >
              <!-- Left: name + date -->
              <div class="match-left">
                <p class="body-strong text-text-primary">{match.sessionName || 'Match'}</p>
                <p class="caption mt-0.5 text-text-secondary">{formatDate(match.startedAt)}</p>
              </div>

              <!-- Middle: result + set diff -->
              <div class="match-mid">
                <span class="result-badge result-{match.result}">{match.result}</span>
                {#if match.setDifferential !== 0}
                  <span class="set-diff {match.setDifferential > 0 ? 'positive' : 'negative'}">
                    {setLabel(match.setDifferential)}
                  </span>
                {/if}
              </div>

              <!-- Right: composure + rushing -->
              <div class="match-stats">
                <div class="stat-cell">
                  <span class="card-label">Composure</span>
                  <span class="body-strong {composureColor(match.composure)}">{match.composure}/10</span>
                </div>
                <div class="stat-cell">
                  <span class="card-label">Rushing</span>
                  <span class="body-strong text-text-primary">{match.rushingIndex.toFixed(2)}</span>
                </div>
              </div>

              {#if canOpen}
                <span class="chevron">›</span>
              {/if}
            </button>
          {/each}
        </div>
      {/if}
    </GlassCard>
  {:else if $opponentDetailLoading}
    <GlassCard className="p-6 space-y-4">
      <Skeleton class="h-4 w-28" />
      <Skeleton class="h-10 w-56" />
      <div class="grid gap-4 sm:grid-cols-2">
        <Skeleton class="h-10 w-full" />
        <Skeleton class="h-10 w-full" />
      </div>
      <Skeleton class="h-10 w-full" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-10 w-24" />
    </GlassCard>

    <GlassCard className="p-6">
      <Skeleton class="mb-4 h-6 w-40" />
      <div class="space-y-2">
        {#each Array(4) as _}
          <Skeleton class="h-14 w-full" />
        {/each}
      </div>
    </GlassCard>
  {:else}
    <p class="caption text-text-secondary">Select an opponent first.</p>
  {/if}

  {#if showDeleteConfirm && form}
    <div
      class="modal-backdrop"
      role="button"
      tabindex="0"
      aria-label="Close delete confirmation"
      onclick={(e) => {
        if (e.target === e.currentTarget && !deleting) {
          showDeleteConfirm = false;
        }
      }}
      onkeydown={(e) => {
        if ((e.key === 'Enter' || e.key === ' ') && !deleting) {
          e.preventDefault();
          showDeleteConfirm = false;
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
          This will soft-delete <span class="body-strong text-text-primary">{form.name}</span>. Sessions stay intact.
        </p>
        <div class="mt-5 flex justify-end gap-2">
          <Button variant="outline" onclick={() => (showDeleteConfirm = false)} disabled={deleting}>Cancel</Button>
          <Button onclick={confirmDelete} disabled={deleting}>{deleting ? 'Deleting...' : 'Delete'}</Button>
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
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

  .stat-chip {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 2px;
    background: var(--row-surface);
    border: 1px solid rgba(36, 36, 36, 0.08);
    border-radius: 10px;
    padding: 8px 14px;
    flex-shrink: 0;
  }

  .match-list {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .match-row {
    appearance: none;
    border: 1px solid rgba(36, 36, 36, 0.08);
    background: var(--row-surface);
    width: 100%;
    text-align: left;
    cursor: default;
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 12px 14px;
    border-radius: 10px;
    transition: background 100ms ease;
  }

  .match-row.clickable {
    cursor: pointer;
  }

  .match-row.clickable:hover {
    background: rgba(71, 66, 58, 0.1);
  }

  .match-left {
    flex: 1;
    min-width: 0;
  }

  .match-mid {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .match-stats {
    display: flex;
    gap: 20px;
    flex-shrink: 0;
  }

  .stat-cell {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 1px;
  }

  .result-badge {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    padding: 3px 8px;
    border-radius: 6px;
    line-height: 1.4;
  }

  .result-win {
    background: rgba(115, 186, 74, 0.14);
    color: #3d7a20;
  }

  .result-loss {
    background: rgba(200, 60, 60, 0.1);
    color: #a02828;
  }

  .result-session {
    background: rgba(71, 66, 58, 0.08);
    color: var(--text-secondary);
  }

  .set-diff {
    font-size: 13px;
    font-weight: 600;
  }

  .set-diff.positive {
    color: #3d7a20;
  }

  .set-diff.negative {
    color: #a02828;
  }

  .chevron {
    color: var(--text-secondary);
    font-size: 20px;
    opacity: 0.4;
    line-height: 1;
    flex-shrink: 0;
  }
</style>
