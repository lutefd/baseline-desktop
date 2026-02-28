<script lang="ts">
  import MetricCard from '$lib/components/primitives/MetricCard.svelte';
  import SparklineCard from '$lib/components/primitives/SparklineCard.svelte';
  import { overview, trends } from '$lib/state/app';

  function latestValue(points: Array<{ date: string; value: number }>): string {
    if (points.length === 0) return '--';
    return points[points.length - 1].value.toFixed(2);
  }
</script>

<div class="space-y-5 p-6">
  <section class="grid gap-4 lg:grid-cols-3">
    <MetricCard label="Sessions" value={$overview ? String($overview.totalSessions) : '--'} />
    <MetricCard label="Win Rate" value={$overview ? `${Math.round($overview.winRate * 100)}%` : '--'} accent />
    <MetricCard
      label="Average Score"
      value={$overview ? $overview.avgSessionScore.toFixed(1) : '--'}
    />
  </section>

  <section>
    <h2 class="section-title mb-3">Trends Snapshot</h2>
    <div class="grid gap-4 lg:grid-cols-2">
      {#each $trends.slice(0, 2) as trend}
        <SparklineCard
          title={trend.metric}
          value={latestValue(trend.points)}
          points={trend.points.map((p) => p.value)}
          selectedIndex={Math.max(0, trend.points.length - 1)}
        />
      {/each}
    </div>
  </section>
</div>
