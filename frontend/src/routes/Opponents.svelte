<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import Pill from '$lib/components/primitives/Pill.svelte';
  import { loadOpponent, opponents } from '$lib/state/app';
  import { navigate } from '$lib/utils/router';

  async function openDetail(id: string) {
    await loadOpponent(id);
    navigate('opponent-detail');
  }
</script>

<div class="p-6">
  <h2 class="section-title mb-3">Opponents</h2>
  <div class="grid gap-3">
    {#each $opponents as opponent}
      <button class="w-full text-left" on:click={() => openDetail(opponent.id)}>
        <GlassCard className="flex items-center justify-between p-4">
          <div>
            <p class="body-strong text-text-primary">{opponent.name}</p>
            <p class="caption text-text-secondary">Updated: {new Date(opponent.updatedAt).toLocaleDateString()}</p>
          </div>
          <div class="flex gap-2">
            {#if opponent.dominantHand}<Pill text={opponent.dominantHand} />{/if}
            {#if opponent.playStyle}<Pill text={opponent.playStyle} />{/if}
          </div>
        </GlassCard>
      </button>
    {/each}
  </div>
</div>
