<script lang="ts">
  import MetricCard from '$lib/components/primitives/MetricCard.svelte';
  import SparklineCard from '$lib/components/primitives/SparklineCard.svelte';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { overview, overviewLoading, trends, trendsLoading } from '$lib/state/app';

  function latestValue(points: Array<{ date: string; value: number }>): string {
    if (points.length === 0) return '--';
    return points[points.length - 1].value.toFixed(2);
  }
</script>

<div class="space-y-6 p-7">
  <h1 class="page-title">Dashboard</h1>

  {#if $overviewLoading && !$overview}
    <section class="grid gap-4 lg:grid-cols-4">
      {#each Array(4) as _}
        <div class="rounded-[14px] border border-black/10 bg-white/75 p-4">
          <Skeleton class="mb-3 h-3 w-20" />
          <Skeleton class="h-8 w-16" />
        </div>
      {/each}
    </section>
  {:else}
    <section class="grid gap-4 lg:grid-cols-4">
      <MetricCard label="Sessions" value={$overview ? String($overview.totalSessions) : '--'} />
      <MetricCard label="Matches" value={$overview ? String($overview.totalMatches) : '--'} />
      <MetricCard label="Win Rate" value={$overview ? `${Math.round($overview.winRate * 100)}%` : '--'} accent />
      <MetricCard
        label="Avg Composure"
        value={$overview ? $overview.avgSessionScore.toFixed(1) : '--'}
      />
    </section>
  {/if}

  <section>
    <h2 class="section-title mb-4">Trends Snapshot</h2>
    {#if $trendsLoading && $trends.length === 0}
      <div class="grid gap-4 lg:grid-cols-2">
        {#each Array(2) as _}
          <div class="rounded-[14px] border border-black/10 bg-white/75 p-4">
            <div class="mb-4 flex items-start justify-between">
              <Skeleton class="h-4 w-32" />
              <Skeleton class="h-6 w-14" />
            </div>
            <Skeleton class="h-20 w-full" />
          </div>
        {/each}
      </div>
    {:else}
      <div class="grid gap-4 lg:grid-cols-2">
        {#each $trends.slice(0, 2) as trend}
          <SparklineCard
            title={trend.metric}
            value={latestValue(trend.points)}
            points={trend.points}
          />
        {/each}
      </div>
    {/if}
  </section>
</div>
