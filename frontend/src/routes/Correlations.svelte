<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { correlations } from '$lib/state/app';
</script>

<div class="p-6">
  <h2 class="section-title mb-3">Correlations</h2>
  <div class="grid gap-3">
    {#each $correlations as item}
      <GlassCard className="flex items-center justify-between p-4">
        <div>
          <p class="body-strong text-text-primary">{item.label}</p>
          <p class="caption text-text-secondary">Sample size: {item.sampleSize}</p>
        </div>
        <p class="body text-text-primary">
          {item.coefficient === null ? 'Insufficient data' : item.coefficient.toFixed(2)}
        </p>
      </GlassCard>
    {/each}
  </div>
</div>
