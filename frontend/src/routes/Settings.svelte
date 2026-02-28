<script lang="ts">
  import { api } from '$lib/api/client';
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { settingsReady } from '$lib/state/app';

  let baseUrl = '';
  let token = '';
  let message = '';
  let testing = false;
  let saving = false;

  async function testConnection() {
    testing = true;
    message = '';
    try {
      const result = await api.testConnection(baseUrl, token);
      message = result.message;
    } catch (err) {
      message = err instanceof Error ? err.message : 'Connection test failed';
    } finally {
      testing = false;
    }
  }

  async function save() {
    saving = true;
    message = '';
    try {
      await api.saveSettings(baseUrl, token);
      settingsReady.set(true);
      message = 'Saved successfully';
    } catch (err) {
      message = err instanceof Error ? err.message : 'Save failed';
    } finally {
      saving = false;
    }
  }
</script>

<div class="mx-auto max-w-2xl p-6">
  <h1 class="section-title mb-4">Connection Settings</h1>
  <GlassCard className="p-6">
    <label class="mb-3 block">
      <span class="card-label">Base URL</span>
      <input bind:value={baseUrl} class="field" placeholder="https://api.example.com" />
    </label>

    <label class="mb-5 block">
      <span class="card-label">API Token</span>
      <input bind:value={token} class="field" type="password" placeholder="••••••••" />
    </label>

    <div class="flex gap-3">
      <button class="btn ghost" on:click={testConnection} disabled={testing}>Test Connection</button>
      <button class="btn solid" on:click={save} disabled={saving}>Save</button>
    </div>

    {#if message}
      <p class="caption mt-4 text-text-secondary">{message}</p>
    {/if}
  </GlassCard>
</div>

<style>
  .field {
    margin-top: 8px;
    width: 100%;
    border: 1px solid rgba(18, 38, 63, 0.15);
    border-radius: 12px;
    padding: 10px 12px;
    background: rgba(255, 255, 255, 0.8);
    font-size: 16px;
  }

  .btn {
    border-radius: var(--radius-pill);
    padding: 10px 14px;
    border: 1px solid transparent;
    font-weight: 600;
    transition: opacity 180ms ease, transform 180ms ease;
  }

  .btn.ghost {
    border-color: rgba(18, 38, 63, 0.14);
    background: rgba(255, 255, 255, 0.7);
    color: var(--text-primary);
  }

  .btn.solid {
    background: var(--accent);
    color: white;
  }
</style>
