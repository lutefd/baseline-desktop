export type OverviewResponse = {
  generatedAt: string;
  totalSessions: number;
  winRate: number;
  avgSessionScore: number;
  recentSessions: SessionDigest[];
};

export type SessionDigest = {
  id: string;
  startedAt: string;
  opponentId: string;
  opponent: string;
  result: string;
  overallRate: number;
};

export type TrendSeries = {
  metric: string;
  points: Array<{ date: string; value: number }>;
};

export type CorrelationItem = {
  label: string;
  coefficient: number | null;
  sampleSize: number;
};

export type Opponent = {
  id: string;
  name: string;
  dominantHand?: string;
  playStyle?: string;
  notes?: string;
  updatedAt: string;
};

export type OpponentAnalysis = {
  opponent: Opponent;
  lastMatches: SessionDigest[];
  winRate: number;
};

export type SyncPushResponse = {
  applied: number;
  ignored: number;
};
