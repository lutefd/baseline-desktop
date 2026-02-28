<script lang="ts">
  import SparklineCard from '$lib/components/primitives/SparklineCard.svelte';
  import { trends } from '$lib/state/app';

  let granularity: 'week' | 'month' = 'week';
  let from = '';
  let to = '';

  function latestValue(points: Array<{ date: string; value: number }>): string {
    if (points.length === 0) return '--';
    return points[points.length - 1].value.toFixed(2);
  }
</script>

<div class="space-y-5 p-6">
  <div class="flex flex-wrap items-end gap-3">
    <label>
      <span class="card-label">Granularity</span>
      <select bind:value={granularity} class="field">
        <option value="week">Week</option>
        <option value="month">Month</option>
      </select>
    </label>
    <label>
      <span class="card-label">From</span>
      <input bind:value={from} type="date" class="field" />
    </label>
    <label>
      <span class="card-label">To</span>
      <input bind:value={to} type="date" class="field" />
    </label>
  </div>

  <div class="grid gap-4 lg:grid-cols-2">
    {#each $trends as trend}
      <SparklineCard
        title={trend.metric}
        value={latestValue(trend.points)}
        points={trend.points.map((p) => p.value)}
        selectedIndex={Math.max(0, trend.points.length - 1)}
      />
    {/each}
  </div>
</div>

<style>
  .field {
    margin-top: 8px;
    border: 1px solid rgba(18, 38, 63, 0.15);
    border-radius: 12px;
    padding: 8px 10px;
    background: rgba(255, 255, 255, 0.8);
  }
</style>
