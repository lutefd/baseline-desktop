<script lang="ts">
  export let text: string;
</script>

<span class="pill">{text}</span>

<style>
  .pill {
    display: inline-flex;
    align-items: center;
    padding: 4px 12px;
    border-radius: var(--radius-pill);
    background: var(--row-surface);
    border: 1px solid rgba(18, 38, 63, 0.1);
    font-size: 14px;
    font-weight: 500;
    color: var(--text-secondary);
  }
</style>
