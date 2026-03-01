<script lang="ts">
  import { AreaChart } from 'layerchart';
  import * as Chart from '$lib/components/ui/chart/index.js';
  import GlassCard from './GlassCard.svelte';

  export let title: string;
  export let value: string;
  export let points: Array<{ date: string; value: number }> = [];

  const chartConfig = { value: { label: 'Value', color: 'var(--brand)' } } satisfies Chart.ChartConfig;
  const series = [{ key: 'value', label: title, color: 'var(--brand)' }];
</script>

<GlassCard className="p-5">
  <div class="mb-3 flex items-center justify-between">
    <p class="card-label">{title}</p>
    <p class="body-strong text-text-primary">{value}</p>
  </div>

  {#if points.length > 0}
    <Chart.Container config={chartConfig} class="h-[130px] w-full">
      <AreaChart
        data={points}
        x="date"
        y="value"
        {series}
        axis={false}
        grid={false}
        rule={false}
        points={true}
      />
    </Chart.Container>
  {:else}
    <div class="flex h-[130px] items-center justify-center">
      <p class="caption text-text-secondary">No data yet</p>
    </div>
  {/if}
</GlassCard>
