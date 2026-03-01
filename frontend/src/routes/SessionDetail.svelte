<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { Badge } from '$lib/components/ui/badge';
  import { Button } from '$lib/components/ui/button';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { selectedSession, sessionsLoading } from '$lib/state/app';
  import { navigate } from '$lib/utils/router';

  $: s = $selectedSession;

  function formatDate(d: string): string {
    return new Date(d).toLocaleDateString('en-US', {
      weekday: 'short', month: 'long', day: 'numeric', year: 'numeric'
    });
  }

  function composureColor(c: number): string {
    if (c >= 8) return 'text-[#73ba4a]';
    if (c >= 5) return 'text-[#c8932a]';
    return 'text-rose-600';
  }

  const followedLabels: Record<string, string> = { yes: 'Yes', partial: 'Partial', no: 'No' };
  const typeVariant: Record<string, 'default' | 'secondary' | 'outline'> = {
    match: 'default', friendly: 'outline', class: 'outline'
  };
</script>

<div class="space-y-4 p-6">
  <div class="flex items-center gap-3">
    <Button variant="ghost" size="sm" onclick={() => navigate('sessions')}>← Sessions</Button>
  </div>

  {#if s}
    <GlassCard className="p-5">
      <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="section-title">{s.sessionName}</h2>
          <p class="caption mt-1 text-text-secondary">{formatDate(s.date)}</p>
        </div>
        <div class="flex items-center gap-2">
          <Badge variant={typeVariant[s.sessionType] ?? 'outline'}>{s.sessionType}</Badge>
          <span class="caption text-text-secondary">{s.durationMinutes} min</span>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <!-- Stats -->
        <div>
          <p class="card-label mb-3">Performance</p>
          <div class="grid grid-cols-2 gap-3">
            <div class="stat-box">
              <p class="card-label">Composure</p>
              <p class="card-value {composureColor(s.composure)}">{s.composure}<span class="caption text-text-secondary">/10</span></p>
            </div>
            <div class="stat-box">
              <p class="card-label">Rushed</p>
              <p class="card-value text-text-primary">{s.rushedShots}</p>
            </div>
            <div class="stat-box">
              <p class="card-label">Errors</p>
              <p class="card-value text-text-primary">{s.unforcedErrors}</p>
            </div>
            <div class="stat-box">
              <p class="card-label">Long Rallies</p>
              <p class="card-value text-text-primary">{s.longRallies}</p>
            </div>
            <div class="stat-box">
              <p class="card-label">Dir. Changes</p>
              <p class="card-value text-text-primary">{s.directionChanges}</p>
            </div>
            {#if s.isMatchWin !== undefined && s.isMatchWin !== null}
              <div class="stat-box">
                <p class="card-label">Result</p>
                <p class="body-strong {s.isMatchWin ? 'text-[#73ba4a]' : 'text-rose-600'}">{s.isMatchWin ? 'Win' : 'Loss'}</p>
              </div>
            {/if}
          </div>
        </div>

        <!-- Mental game -->
        <div>
          <p class="card-label mb-3">Mental</p>
          {#if s.focusText}
            <div class="mb-3">
              <p class="card-label">Focus</p>
              <p class="body-strong mt-1 text-text-primary">{s.focusText}</p>
            </div>
          {/if}
          {#if s.followedFocus}
            <div class="mb-3">
              <p class="card-label">Followed focus?</p>
              <p class="body-strong mt-1 text-text-primary">{followedLabels[s.followedFocus] ?? s.followedFocus}</p>
            </div>
          {/if}
          {#if !s.focusText && !s.followedFocus}
            <p class="caption text-text-secondary">No mental game data.</p>
          {/if}
        </div>
      </div>
    </GlassCard>

    {#if s.notes}
      <GlassCard className="p-5">
        <p class="card-label mb-2">Notes</p>
        <p class="body whitespace-pre-wrap text-text-primary">{s.notes}</p>
      </GlassCard>
    {/if}
  {:else if $sessionsLoading}
    <GlassCard className="p-5">
      <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
        <div class="space-y-2">
          <Skeleton class="h-7 w-52" />
          <Skeleton class="h-4 w-44" />
        </div>
        <div class="flex items-center gap-2">
          <Skeleton class="h-6 w-16" />
          <Skeleton class="h-4 w-12" />
        </div>
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="grid grid-cols-2 gap-3">
          {#each Array(6) as _}
            <Skeleton class="h-20 w-full" />
          {/each}
        </div>
        <div class="space-y-3">
          <Skeleton class="h-14 w-full" />
          <Skeleton class="h-14 w-full" />
          <Skeleton class="h-14 w-full" />
        </div>
      </div>
    </GlassCard>
  {:else}
    <p class="caption text-text-secondary">No session selected.</p>
  {/if}
</div>

<style>
  .stat-box {
    border-radius: var(--radius-badge);
    background: var(--row-surface);
    border: 1px solid rgba(36, 36, 36, 0.08);
    padding: 10px 12px;
  }
</style>
