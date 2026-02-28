<script lang="ts">
  export let className = '';
</script>

<section class={`glass-card ${className}`}>
  <div class="highlight"></div>
  <div class="inner-stroke"></div>
  <slot />
</section>

<style>
  .glass-card {
    position: relative;
    overflow: hidden;
    border-radius: var(--radius-card);
    border: 1px solid var(--glass-border);
    background: var(--glass-fill);
    box-shadow: var(--shadow-card);
    backdrop-filter: blur(9px);
    transition: opacity 180ms ease, transform 180ms ease;
  }

  .highlight {
    position: absolute;
    inset: 0;
    background: linear-gradient(145deg, rgba(255, 255, 255, 0.55), rgba(255, 255, 255, 0));
    pointer-events: none;
  }

  .inner-stroke {
    position: absolute;
    inset: 1px;
    border-radius: calc(var(--radius-card) - 1px);
    border: 1px solid var(--glass-inner);
    pointer-events: none;
  }

  .glass-card :global(*) {
    position: relative;
  }
</style>
