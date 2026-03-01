<script lang="ts">
  import SparklineCard from '$lib/components/primitives/SparklineCard.svelte';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { trends, trendsLoading } from '$lib/state/app';

  function latestValue(points: Array<{ date: string; value: number }>): string {
    if (points.length === 0) return '--';
    return points[points.length - 1].value.toFixed(2);
  }
</script>

<div class="space-y-5 p-7">
  <h1 class="page-title">Trends</h1>

  {#if $trendsLoading && $trends.length === 0}
    <div class="grid gap-4 lg:grid-cols-2">
      {#each Array(4) as _}
        <div class="rounded-[14px] border border-black/10 bg-white/75 p-4">
          <div class="mb-4 flex items-start justify-between">
            <Skeleton class="h-4 w-32" />
            <Skeleton class="h-6 w-14" />
          </div>
          <Skeleton class="h-20 w-full" />
        </div>
      {/each}
    </div>
  {:else if $trends.length === 0}
    <p class="caption text-text-secondary">No trend data available.</p>
  {:else}
    <div class="grid gap-4 lg:grid-cols-2">
      {#each $trends as trend}
        <SparklineCard
          title={trend.metric}
          value={latestValue(trend.points)}
          points={trend.points}
        />
      {/each}
    </div>
  {/if}
</div>
