import { derived, writable } from 'svelte/store';
import { api } from '$lib/api/client';
import type {
  CorrelationItem,
  Opponent,
  OpponentAnalysis,
  OverviewResponse,
  TrendSeries
} from '$lib/api/dtos';

export const loading = writable(false);
export const offline = writable(false);
export const settingsReady = writable(false);

export const overview = writable<OverviewResponse | null>(null);
export const trends = writable<TrendSeries[]>([]);
export const correlations = writable<CorrelationItem[]>([]);
export const opponents = writable<Opponent[]>([]);
export const selectedOpponent = writable<OpponentAnalysis | null>(null);

export const needsSetup = derived(settingsReady, ($settingsReady) => !$settingsReady);

export async function bootstrap() {
  loading.set(true);
  try {
    const settings = await api.getSettings();
    settingsReady.set(Boolean(settings.baseUrl) && settings.hasToken);
    if (!settings.baseUrl || !settings.hasToken) return;

    await Promise.all([refreshOverview(), refreshTrends(), refreshCorrelations(), refreshOpponents()]);
    offline.set(false);
  } catch {
    offline.set(true);
  } finally {
    loading.set(false);
  }
}

export async function refreshOverview() {
  overview.set(await api.fetchOverview());
}

export async function refreshTrends() {
  trends.set(await api.fetchTrends());
}

export async function refreshCorrelations() {
  correlations.set(await api.fetchCorrelations());
}

export async function refreshOpponents() {
  opponents.set(await api.fetchOpponents());
}

export async function loadOpponent(id: string) {
  selectedOpponent.set(await api.fetchOpponentDetail(id));
}
