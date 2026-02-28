<script lang="ts">
  import GlassCard from './GlassCard.svelte';

  export let title: string;
  export let value: string;
  export let points: number[] = [];
  export let selectedIndex = -1;

  $: width = 320;
  $: height = 120;
  $: max = Math.max(...points, 1);
  $: min = Math.min(...points, 0);
  $: range = Math.max(max - min, 1);

  function x(i: number): number {
    if (points.length <= 1) return 0;
    return (i / (points.length - 1)) * width;
  }

  function y(v: number): number {
    return height - ((v - min) / range) * (height - 16) - 8;
  }

  $: linePath = points
    .map((p, i) => `${i === 0 ? 'M' : 'L'} ${x(i)} ${y(p)}`)
    .join(' ');

  $: areaPath = `${linePath} L ${width} ${height} L 0 ${height} Z`;
  $: selectedValue = selectedIndex >= 0 ? points[selectedIndex] : null;
</script>

<GlassCard className="p-5">
  <div class="mb-3 flex items-center justify-between">
    <p class="card-label">{title}</p>
    <p class="body-strong text-text-primary">{value}</p>
  </div>

  <svg viewBox={`0 0 ${width} ${height}`} class="h-[130px] w-full">
    <line x1="0" y1="35" x2={width} y2="35" stroke="rgba(96,112,138,0.25)" stroke-dasharray="3 3" />
    <path d={areaPath} fill="rgba(20,136,230,0.15)" />
    <path d={linePath} fill="none" stroke="var(--accent)" stroke-width="2.4" />

    {#each points as p, i}
      <circle cx={x(i)} cy={y(p)} r="2.8" fill="white" stroke="var(--accent)" stroke-width="1.5" />
    {/each}

    {#if selectedIndex >= 0}
      <line
        x1={x(selectedIndex)}
        y1="0"
        x2={x(selectedIndex)}
        y2={height}
        stroke="rgba(20,136,230,0.4)"
        stroke-dasharray="4 4"
      />
      <circle cx={x(selectedIndex)} cy={y(points[selectedIndex])} r="4.5" fill="var(--accent)" />
    {/if}
  </svg>

  {#if selectedValue !== null}
    <div class="badge">Selected: {selectedValue}</div>
  {/if}
</GlassCard>

<style>
  .badge {
    display: inline-block;
    margin-top: 8px;
    padding: 4px 10px;
    border-radius: var(--radius-badge);
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 14px;
    font-weight: 600;
  }
</style>
