<script lang="ts">
  import { api } from '$lib/api/client';
  import { Button } from '$lib/components/ui/button';
  import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card';
  import { Input } from '$lib/components/ui/input';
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

<div class="mx-auto max-w-3xl px-6 py-4">
  <Card class="mx-auto max-w-[760px]">
    <CardHeader class="pb-2">
      <CardTitle>Connection Settings</CardTitle>
    </CardHeader>
    <CardContent class="space-y-6 px-8 pb-8">
      <label class="block">
        <span class="card-label">Base URL</span>
        <Input bind:value={baseUrl} type="url" class="mt-2" placeholder="https://api.example.com" />
      </label>

      <label class="block">
        <span class="card-label">API Token</span>
        <Input bind:value={token} class="mt-2" type="password" placeholder="••••••••" />
      </label>

      <div class="flex gap-3">
        <Button variant="outline" onclick={testConnection} disabled={testing}>Test Connection</Button>
        <Button variant="default" onclick={save} disabled={saving}>Save</Button>
      </div>

      {#if message}
        <p class="caption text-muted-foreground">{message}</p>
      {/if}
    </CardContent>
  </Card>
</div>
