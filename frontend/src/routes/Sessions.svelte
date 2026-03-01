<script lang="ts">
  import GlassCard from '$lib/components/primitives/GlassCard.svelte';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import { sessions, sessionsLoading, selectedSession } from '$lib/state/app';
  import { navigate } from '$lib/utils/router';
  import type { Session } from '$lib/api/dtos';

  function open(session: Session) {
    selectedSession.set(session);
    navigate('session-detail');
  }

  function formatDate(d: string): string {
    return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
  }

  const typeVariant: Record<string, 'default' | 'secondary' | 'outline'> = {
    match: 'default',
    friendly: 'outline',
    class: 'outline'
  };
</script>

<div class="p-6">
  <h2 class="section-title mb-4">Sessions</h2>

  {#if $sessionsLoading && $sessions.length === 0}
    <div class="grid gap-3">
      {#each Array(6) as _}
        <GlassCard className="flex items-center justify-between gap-4 p-4">
          <div class="min-w-0 flex-1">
            <div class="mb-2 flex items-center gap-2">
              <Skeleton class="h-5 w-40" />
              <Skeleton class="h-5 w-16" />
            </div>
            <Skeleton class="h-4 w-44" />
          </div>
          <div class="flex shrink-0 items-center gap-4">
            <div><Skeleton class="h-8 w-12" /></div>
            <div class="hidden sm:block"><Skeleton class="h-8 w-10" /></div>
            <div class="hidden sm:block"><Skeleton class="h-8 w-10" /></div>
          </div>
        </GlassCard>
      {/each}
    </div>
  {:else if $sessions.length === 0}
    <p class="caption text-text-secondary">No sessions found.</p>
  {:else}
    <div class="grid gap-3">
      {#each $sessions as session (session.id)}
        <button class="w-full cursor-pointer appearance-none border-0 bg-transparent p-0 text-left" onclick={() => open(session)}>
          <GlassCard className="flex items-center justify-between gap-4 p-4">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <p class="body-strong truncate text-text-primary">{session.sessionName}</p>
                <Badge variant={typeVariant[session.sessionType] ?? 'outline'}>{session.sessionType}</Badge>
              </div>
              <p class="caption mt-0.5 text-text-secondary">{formatDate(session.date)} · {session.durationMinutes} min</p>
            </div>

            <div class="flex shrink-0 items-center gap-4 text-right">
              <div>
                <p class="card-label">Composure</p>
                <p class="body-strong text-text-primary">{session.composure}<span class="caption text-text-secondary">/10</span></p>
              </div>
              <div class="hidden sm:block">
                <p class="card-label">Rushed</p>
                <p class="body-strong text-text-primary">{session.rushedShots}</p>
              </div>
              <div class="hidden sm:block">
                <p class="card-label">Errors</p>
                <p class="body-strong text-text-primary">{session.unforcedErrors}</p>
              </div>
            </div>
          </GlassCard>
        </button>
      {/each}
    </div>
  {/if}
</div>
