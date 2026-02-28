<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { api } from '$lib/api/client';
  import type { Opponent, SessionDigest } from '$lib/api/dtos';
  import { refreshOpponents, selectedOpponent } from '$lib/state/app';

  let message = '';
  let saving = false;
  let form: Opponent | null = null;
  let matchHistory: SessionDigest[] = [];

  $: form =
    $selectedOpponent && {
      ...$selectedOpponent.opponent
    };
  $: matchHistory = $selectedOpponent ? $selectedOpponent.lastMatches : [];

  async function save() {
    if (!form) return;
    saving = true;
    message = '';
    try {
      const result = await api.saveOpponent(form);
      if (result.ignored > 0) {
        message = 'Conflict detected. Refreshing latest data.';
      } else {
        message = 'Saved successfully.';
      }
      await refreshOpponents();
    } catch (err) {
      message = err instanceof Error ? err.message : 'Save failed';
    } finally {
      saving = false;
    }
  }
</script>

<div class="space-y-4 p-6">
  {#if form}
    <GlassCard className="p-5">
      <h2 class="section-title mb-4">{form.name}</h2>

      <div class="grid gap-3 md:grid-cols-2">
        <label>
          <span class="card-label">Name</span>
          <input bind:value={form.name} class="field" />
        </label>
        <label>
          <span class="card-label">Dominant Hand</span>
          <input bind:value={form.dominantHand} class="field" />
        </label>
      </div>

      <label class="mt-3 block">
        <span class="card-label">Play Style</span>
        <input bind:value={form.playStyle} class="field" />
      </label>

      <label class="mt-3 block">
        <span class="card-label">Notes</span>
        <textarea bind:value={form.notes} class="field min-h-[90px]"></textarea>
      </label>

      <button class="btn mt-4" on:click={save} disabled={saving}>Save Metadata</button>
      {#if message}<p class="caption mt-3 text-text-secondary">{message}</p>{/if}
    </GlassCard>

    <GlassCard className="p-5">
      <h3 class="body-strong mb-2">Recent Match History</h3>
      <div class="grid gap-2">
        {#each matchHistory as match}
          <div class="row">
            <span>{new Date(match.startedAt).toLocaleDateString()}</span>
            <span>{match.result}</span>
            <span>{match.overallRate.toFixed(2)}</span>
          </div>
        {/each}
      </div>
    </GlassCard>
  {:else}
    <p class="caption">Select an opponent first.</p>
  {/if}
</div>

<style>
  .field {
    margin-top: 8px;
    width: 100%;
    border: 1px solid rgba(18, 38, 63, 0.15);
    border-radius: 12px;
    padding: 8px 10px;
    background: rgba(255, 255, 255, 0.8);
  }

  .btn {
    border-radius: var(--radius-pill);
    border: none;
    padding: 10px 14px;
    background: var(--accent);
    color: white;
    font-weight: 600;
    transition: opacity 180ms ease, transform 180ms ease;
  }

  .row {
    display: grid;
    grid-template-columns: 1fr auto auto;
    gap: 12px;
    border-radius: 12px;
    border: 1px solid rgba(18, 38, 63, 0.1);
    background: rgba(255, 255, 255, 0.7);
    padding: 10px 12px;
    font-size: 14px;
  }
</style>
