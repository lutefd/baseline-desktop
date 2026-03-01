import type {
  CorrelationItem,
  DeepAnalysisResponse,
  Opponent,
  OpponentAnalysis,
  OverviewResponse,
  Session,
  SyncPushResponse,
  TrendSeries
} from './dtos';

// Wails generates runtime bindings at build time; this keeps type-safe call sites in frontend code.
declare global {
  interface Window {
    go?: {
      app?: {
        App?: {
          GetSettings: () => Promise<{ baseUrl: string; hasToken: boolean }>;
          SaveSettings: (baseURL: string, token: string) => Promise<void>;
          TestConnection: (baseURL: string, token: string) => Promise<{ ok: boolean; message: string }>;
          FetchOverview: () => Promise<OverviewResponse>;
          FetchTrends: () => Promise<TrendSeries[]>;
          FetchCorrelations: () => Promise<CorrelationItem[]>;
          FetchSessions: () => Promise<Session[]>;
          FetchOpponents: () => Promise<Opponent[]>;
          FetchOpponentDetail: (id: string) => Promise<OpponentAnalysis>;
          SaveOpponent: (opponent: Opponent) => Promise<SyncPushResponse>;
          FetchDeepAnalysis: (granularity: string, from: string, to: string) => Promise<DeepAnalysisResponse>;
        };
      };
    };
  }
}

function backend() {
  const api = window.go?.app?.App;
  if (!api) throw new Error('Wails backend bindings are not available');
  return api;
}

export const api = {
  getSettings: () => backend().GetSettings(),
  saveSettings: (baseURL: string, token: string) => backend().SaveSettings(baseURL, token),
  testConnection: (baseURL: string, token: string) => backend().TestConnection(baseURL, token),
  fetchOverview: () => backend().FetchOverview(),
  fetchTrends: () => backend().FetchTrends(),
  fetchCorrelations: () => backend().FetchCorrelations(),
  fetchSessions: () => backend().FetchSessions(),
  fetchOpponents: () => backend().FetchOpponents(),
  fetchOpponentDetail: (id: string) => backend().FetchOpponentDetail(id),
  saveOpponent: (opponent: Opponent) => backend().SaveOpponent(opponent),
  fetchDeepAnalysis: (granularity: string, from: string, to: string) =>
    backend().FetchDeepAnalysis(granularity, from, to)
};
