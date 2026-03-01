<script lang="ts">
  export let className = '';
</script>

<div class={`glass-card ${className}`}>
  <slot />
</div>

<style>
  .glass-card {
    position: relative;
    overflow: hidden;
    border-radius: var(--radius-card);
    border: 1px solid rgba(255, 255, 255, 0.72);
    background: rgba(248, 249, 251, 0.56);
    box-shadow: 0 2px 12px rgba(0, 0, 0, 0.05), 0 8px 28px rgba(0, 0, 0, 0.06);
    backdrop-filter: blur(14px);
    -webkit-backdrop-filter: blur(14px);
  }
</style>
