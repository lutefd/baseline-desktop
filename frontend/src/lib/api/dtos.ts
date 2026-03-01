export type OverviewResponse = {
  generatedAt: string;
  totalSessions: number;
  totalMatches: number;
  winRate: number;
  avgRushingIndex: number;
  avgSessionScore: number;
  composureSlope: number;
  rushingSlope: number;
  recentSessions: SessionDigest[];
};

export type SessionDigest = {
  id: string;
  startedAt: string;
  opponentId: string;
  opponent: string;
  sessionName: string;
  result: string;
  setDifferential: number;
  composure: number;
  rushingIndex: number;
  overallRate: number;
};

export type Session = {
  id: string;
  userId?: string;
  opponentId?: string | null;
  sessionName: string;
  sessionType: 'class' | 'friendly' | 'match';
  date: string;
  durationMinutes: number;
  rushedShots: number;
  unforcedErrors: number;
  longRallies: number;
  directionChanges: number;
  composure: number;
  focusText?: string | null;
  followedFocus?: 'yes' | 'partial' | 'no' | null;
  isMatchWin?: boolean | null;
  notes?: string | null;
  createdAt?: string;
  updatedAt?: string;
};

export type TrendSeries = {
  metric: string;
  points: Array<{ date: string; value: number }>;
};

export type CorrelationItem = {
  label: string;
  coefficient?: number;
};

export type Opponent = {
  id: string;
  identityKey: string;
  userId?: string;
  name: string;
  dominantHand?: 'left' | 'right' | 'unknown' | null;
  playStyle?: string | null;
  notes?: string | null;
  createdAt?: string;
  updatedAt?: string;
  deletedAt?: string | null;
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

export type DriftBucket = {
  sessions: number;
  matches: number;
  avgRushingIndex: number;
  avgComposure: number;
  winRate: number;
};

export type MatchVsClassDrift = {
  class: DriftBucket;
  match: DriftBucket;
  deltaRushingIndex: number;
  deltaComposure: number;
};

export type ComposureBucket = {
  winRate: number;
  avgRushingIndex: number;
  avgComposure: number;
  sessions: number;
  matches: number;
};

export type ComposureThresholds = {
  low: ComposureBucket;
  mid: ComposureBucket;
  high: ComposureBucket;
};

export type FocusBucket = {
  avgRushingIndex: number;
  winRate: number;
  sessions: number;
  matches: number;
};

export type FocusAdherence = {
  yes: FocusBucket;
  partial: FocusBucket;
  no: FocusBucket;
};

export type DeepTrendPoint = {
  bucketStartDate: string;
  value: number;
  sessions: number;
};

export type OpponentShift = {
  opponentName: string;
  matches: number;
  avgRushingIndex: number;
  avgComposure: number;
  avgSetDifferential: number;
  rushingSlope: number;
  composureSlope: number;
};

export type VolatilityPoint = {
  weekStartDate: string;
  composureStdDev: number;
  rushingStdDev: number;
  sessions: number;
};

export type ClutchIndicator = {
  clutchMatches: number;
  clutchMatchesWithResult: number;
  winRate: number;
};

export type FatigueSignal = {
  adjacentDayPairs: number;
  avgNextDayRushingDelta: number;
  avgNextDayComposureDelta: number;
  weekendPairs: number;
  saturdayToSundayRushing: number | null;
};

export type DeepAnalysisResponse = {
  matchVsClassBehavioralDrift: MatchVsClassDrift;
  composureThresholdAnalysis: ComposureThresholds;
  focusAdherenceImpact: FocusAdherence;
  rallyDensityTrend: DeepTrendPoint[];
  directionChangesTrend: DeepTrendPoint[];
  setDifferentialTrend: DeepTrendPoint[];
  opponentBehavioralShift: OpponentShift[];
  weeklyVolatility: VolatilityPoint[];
  clutchIndicator: ClutchIndicator;
  fatigueSignal: FatigueSignal;
};
