import { derived, get, writable } from "svelte/store";
import { api } from "$lib/api/client";
import type { Route } from "$lib/utils/router";
import type {
	CorrelationItem,
	DeepAnalysisResponse,
	Opponent,
	OpponentAnalysis,
	OverviewResponse,
	Session,
	TrendSeries,
} from "$lib/api/dtos";

export const loading = writable(false);
export const offline = writable(false);
export const settingsReady = writable(false);

export const overview = writable<OverviewResponse | null>(null);
export const overviewLoading = writable(false);
export const trends = writable<TrendSeries[]>([]);
export const trendsLoading = writable(false);
export const correlations = writable<CorrelationItem[]>([]);
export const correlationsLoading = writable(false);
export const sessions = writable<Session[]>([]);
export const sessionsLoading = writable(false);
export const selectedSession = writable<Session | null>(null);
export const opponents = writable<Opponent[]>([]);
export const opponentsLoading = writable(false);
export const selectedOpponent = writable<OpponentAnalysis | null>(null);
export const opponentDetailLoading = writable(false);
export const deepAnalysis = writable<DeepAnalysisResponse | null>(null);
export const deepLoading = writable(false);

export const BACKGROUND_SYNC_INTERVAL_MS = 120000;

let syncInFlight: Promise<void> | null = null;
let lastSyncAt = 0;
const MIN_SYNC_GAP_MS = 10000;

export const needsSetup = derived(
	settingsReady,
	($settingsReady) => !$settingsReady,
);

export async function bootstrap() {
	loading.set(true);
	try {
		if (!(await ensureSettingsReady())) return;
		await runSync(async () => {
			await Promise.all([
				refreshOverview(),
				refreshTrends(),
				refreshCorrelations(),
				refreshSessions(),
				refreshOpponents(),
			]);
		});
	} catch {
		offline.set(true);
	} finally {
		loading.set(false);
	}
}

async function ensureSettingsReady(): Promise<boolean> {
	if (get(settingsReady)) return true;
	try {
		const settings = await api.getSettings();
		const ready = Boolean(settings.baseUrl) && settings.hasToken;
		settingsReady.set(ready);
		return ready;
	} catch {
		offline.set(true);
		return false;
	}
}

async function runSync(task: () => Promise<void>): Promise<void> {
	if (syncInFlight) return syncInFlight;
	syncInFlight = (async () => {
		try {
			await task();
			offline.set(false);
		} catch {
			offline.set(true);
		} finally {
			lastSyncAt = Date.now();
			syncInFlight = null;
		}
	})();
	return syncInFlight;
}

function shouldSkipSync(force: boolean): boolean {
	if (force) return false;
	return Date.now() - lastSyncAt < MIN_SYNC_GAP_MS;
}

export async function refreshForRoute(route: Route, options?: { force?: boolean }) {
	const force = options?.force === true;
	if (shouldSkipSync(force)) return;
	if (!(await ensureSettingsReady())) return;

	await runSync(async () => {
		const tasks: Array<Promise<unknown>> = [refreshOverview(), refreshSessions(), refreshOpponents()];

		switch (route) {
			case "trends":
				tasks.push(refreshTrends());
				break;
			case "correlations":
				tasks.push(refreshCorrelations());
				break;
			case "deep-analysis":
				tasks.push(refreshDeepAnalysis());
				break;
			case "opponent-detail": {
				const currentOpponentID = get(selectedOpponent)?.opponent.id;
				if (currentOpponentID) {
					tasks.push(loadOpponent(currentOpponentID));
				}
				break;
			}
			default:
				break;
		}

		await Promise.all(tasks);
	});
}

export async function refreshOverview() {
	overviewLoading.set(true);
	try {
		overview.set(await api.fetchOverview());
	} finally {
		overviewLoading.set(false);
	}
}

export async function refreshTrends() {
	trendsLoading.set(true);
	try {
		trends.set(await api.fetchTrends());
	} finally {
		trendsLoading.set(false);
	}
}

export async function refreshCorrelations() {
	correlationsLoading.set(true);
	try {
		correlations.set(await api.fetchCorrelations());
	} finally {
		correlationsLoading.set(false);
	}
}

export async function refreshSessions() {
	sessionsLoading.set(true);
	try {
		const next = await api.fetchSessions();
		sessions.set(next);

		const current = get(selectedSession);
		if (current) {
			const latest = next.find((item) => item.id === current.id);
			if (latest) {
				selectedSession.set(latest);
			}
		}
	} finally {
		sessionsLoading.set(false);
	}
}

export async function refreshOpponents() {
	opponentsLoading.set(true);
	try {
		const next = await api.fetchOpponents();
		opponents.set(next.filter((item) => !item.deletedAt));
	} finally {
		opponentsLoading.set(false);
	}
}

export async function loadOpponent(id: string) {
	opponentDetailLoading.set(true);
	try {
		selectedOpponent.set(await api.fetchOpponentDetail(id));
	} finally {
		opponentDetailLoading.set(false);
	}
}

export async function deleteOpponent(opponent: Opponent): Promise<{ stale: boolean }> {
	const now = new Date().toISOString();
	const tombstone: Opponent = {
		...opponent,
		id: opponent.id,
		identityKey: opponent.identityKey || opponent.id,
		updatedAt: now,
		deletedAt: now,
	};

	const result = await api.saveOpponent(tombstone);
	await refreshOpponents();

	if (get(selectedOpponent)?.opponent.id === opponent.id) {
		selectedOpponent.set(null);
	}

	return { stale: result.ignored > 0 };
}

export async function refreshDeepAnalysis(granularity = "week", from = "", to = "") {
	deepLoading.set(true);
	try {
		deepAnalysis.set(await api.fetchDeepAnalysis(granularity, from, to));
	} catch {
		// keep stale data
	} finally {
		deepLoading.set(false);
	}
}
