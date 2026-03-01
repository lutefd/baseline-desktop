<script lang="ts">
  export let text: string;
</script>

<span class="pill">{text}</span>

<style>
  .pill {
    display: inline-flex;
    align-items: center;
    padding: 4px 10px;
    border-radius: var(--radius-pill);
    background: var(--row-surface);
    border: 1px solid rgba(36, 36, 36, 0.12);
    font-size: 12px;
    font-weight: 500;
    color: var(--text-secondary);
    text-transform: capitalize;
  }
</style>
