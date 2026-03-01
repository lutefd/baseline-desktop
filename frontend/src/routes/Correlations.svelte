<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { correlations, correlationsLoading } from '$lib/state/app';

  const descriptions: Record<string, string> = {
    'Composure vs Win': 'Higher composure → better win rate',
    'Rushing vs Win': 'More rushed shots → worse win rate',
    'Focus vs Rushing': 'Following focus → fewer rushed shots',
    'Long Rallies vs Win': 'More long rallies → better win rate'
  };

  function barLeft(c: number): string {
    return c >= 0 ? '50%' : `${(0.5 + c * 0.5) * 100}%`;
  }

  function barWidth(c: number): string {
    return `${Math.abs(c) * 50}%`;
  }
</script>

<div class="p-6">
  <h2 class="section-title mb-4">Correlations</h2>
  {#if $correlationsLoading && $correlations.length === 0}
    <div class="grid gap-3">
      {#each Array(4) as _}
        <GlassCard className="p-4">
          <div class="mb-3 flex items-start justify-between gap-3">
            <div class="space-y-2">
              <Skeleton class="h-5 w-40" />
              <Skeleton class="h-4 w-52" />
            </div>
            <Skeleton class="h-6 w-14" />
          </div>
          <Skeleton class="h-2 w-full" />
          <div class="mt-2 flex justify-between">
            <Skeleton class="h-3 w-4" />
            <Skeleton class="h-3 w-3" />
            <Skeleton class="h-3 w-4" />
          </div>
        </GlassCard>
      {/each}
    </div>
  {:else}
    <div class="grid gap-3">
      {#each $correlations as item}
        <GlassCard className="p-4">
        <div class="mb-3 flex items-start justify-between gap-3">
          <div>
            <p class="body-strong text-text-primary">{item.label}</p>
            <p class="caption text-text-secondary">{descriptions[item.label] ?? ''}</p>
          </div>
          <p class="body-strong shrink-0 tabular-nums {item.coefficient == null ? 'text-text-secondary' : item.coefficient >= 0 ? 'text-[#73ba4a]' : 'text-rose-600'}">
            {item.coefficient == null ? '—' : (item.coefficient >= 0 ? '+' : '') + item.coefficient.toFixed(2)}
          </p>
        </div>

        {#if item.coefficient != null}
          <!-- Correlation bar: centered at 50%, fills left (negative) or right (positive) -->
          <div class="relative h-1.5 w-full overflow-hidden rounded-full bg-black/8">
            <div class="absolute inset-y-0 w-px bg-black/20" style="left: 50%"></div>
            <div
              class="absolute inset-y-0 rounded-full {item.coefficient >= 0 ? 'bg-[#73ba4a]' : 'bg-rose-500'}"
              style="left: {barLeft(item.coefficient)}; width: {barWidth(item.coefficient)}"
            ></div>
          </div>
          <div class="mt-1 flex justify-between">
            <span class="caption text-text-secondary">−1</span>
            <span class="caption text-text-secondary">0</span>
            <span class="caption text-text-secondary">+1</span>
          </div>
        {:else}
          <p class="caption text-text-secondary">Insufficient data</p>
        {/if}
        </GlassCard>
      {/each}
    </div>
  {/if}
</div>
