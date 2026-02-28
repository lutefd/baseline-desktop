<script lang="ts">
  import GlassCard from './GlassCard.svelte';

  export let label: string;
  export let value: string;
  export let accent = false;
</script>

<GlassCard className="p-5">
  <p class="card-label mb-2">{label}</p>
  <p class={`card-value ${accent ? 'text-accent' : 'text-text-primary'}`}>{value}</p>
  <slot />
</GlassCard>
