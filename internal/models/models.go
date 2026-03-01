package models

import "time"

type Health struct {
	OK bool `json:"ok"`
}

// Session is the full session model returned by /v1/sessions.
type Session struct {
	ID               string     `json:"id"`
	UserID           string     `json:"userId,omitempty"`
	OpponentID       *string    `json:"opponentId,omitempty"`
	SessionName      string     `json:"sessionName"`
	SessionType      string     `json:"sessionType"`
	Date             time.Time  `json:"date"`
	DurationMinutes  int        `json:"durationMinutes"`
	RushedShots      int        `json:"rushedShots"`
	UnforcedErrors   int        `json:"unforcedErrors"`
	LongRallies      int        `json:"longRallies"`
	DirectionChanges int        `json:"directionChanges"`
	Composure        int        `json:"composure"`
	FocusText        *string    `json:"focusText,omitempty"`
	FollowedFocus    *string    `json:"followedFocus,omitempty"`
	IsMatchWin       *bool      `json:"isMatchWin,omitempty"`
	Notes            *string    `json:"notes,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	DeletedAt        *time.Time `json:"deletedAt,omitempty"`
}

type OverviewResponse struct {
	GeneratedAt     time.Time       `json:"generatedAt"`
	TotalSessions   int             `json:"totalSessions"`
	TotalMatches    int             `json:"totalMatches"`
	WinRate         float64         `json:"winRate"`
	AvgRushingIndex float64         `json:"avgRushingIndex"`
	AvgSessionScore float64         `json:"avgSessionScore"`
	ComposureSlope  float64         `json:"composureSlope"`
	RushingSlope    float64         `json:"rushingSlope"`
	RecentSessions  []SessionDigest `json:"recentSessions"`
}

type OverviewResponseRaw struct {
	WinRate                   float64   `json:"winRate"`
	AvgComposure              float64   `json:"avgComposure"`
	AvgRushingIndex           float64   `json:"avgRushingIndex"`
	ImprovementSlopeComposure float64   `json:"improvementSlopeComposure"`
	ImprovementSlopeRushing   float64   `json:"improvementSlopeRushing"`
	TotalMatches              int       `json:"totalMatches"`
	RecentSessions            []Session `json:"recentSessions"`
}

type SessionDigest struct {
	ID              string    `json:"id"`
	StartedAt       time.Time `json:"startedAt"`
	OpponentID      string    `json:"opponentId"`
	Opponent        string    `json:"opponent"`
	SessionName     string    `json:"sessionName"`
	Result          string    `json:"result"`
	SetDifferential int       `json:"setDifferential"`
	Composure       int       `json:"composure"`
	RushingIndex    float64   `json:"rushingIndex"`
	OverallRate     float64   `json:"overallRate"`
}

type TrendPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type TrendSeries struct {
	Metric string       `json:"metric"`
	Points []TrendPoint `json:"points"`
}

type TrendBucketRaw struct {
	BucketStartDate time.Time `json:"bucketStartDate"`
	AvgComposure    float64   `json:"avgComposure"`
	AvgRushingIndex float64   `json:"avgRushingIndex"`
	WinRate         float64   `json:"winRate"`
}

type TrendsResponseRaw struct {
	Granularity string           `json:"granularity"`
	Series      []TrendBucketRaw `json:"series"`
}

type CorrelationItem struct {
	Label       string   `json:"label"`
	Coefficient *float64 `json:"coefficient"`
}

type CorrelationsResponseRaw struct {
	ComposureVsWin         *float64 `json:"composureVsWin"`
	RushingVsWin           *float64 `json:"rushingVsWin"`
	FollowedFocusVsRushing *float64 `json:"followedFocusVsRushing"`
	LongRalliesVsWin       *float64 `json:"longRalliesVsWin"`
}

type Opponent struct {
	ID           string     `json:"id"`
	IdentityKey  string     `json:"identityKey"`
	Name         string     `json:"name"`
	DominantHand string     `json:"dominantHand,omitempty"`
	PlayStyle    string     `json:"playStyle,omitempty"`
	Notes        string     `json:"notes,omitempty"`
	CreatedAt    *time.Time `json:"createdAt,omitempty"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	DeletedAt    *time.Time `json:"deletedAt,omitempty"`
}

type OpponentAnalysis struct {
	Opponent    Opponent        `json:"opponent"`
	LastMatches []SessionDigest `json:"lastMatches"`
	WinRate     float64         `json:"winRate"`
}

type MatchHistoryItemRaw struct {
	SessionID       string    `json:"sessionId"`
	Date            time.Time `json:"date"`
	SessionName     string    `json:"sessionName"`
	IsMatchWin      *bool     `json:"isMatchWin"`
	SetDifferential int       `json:"setDifferential"`
	Composure       int       `json:"composure"`
	RushingIndex    float64   `json:"rushingIndex"`
}

type OpponentAnalysisResponseRaw struct {
	MatchesPlayed int                   `json:"matchesPlayed"`
	WinRate       float64               `json:"winRate"`
	MatchHistory  []MatchHistoryItemRaw `json:"matchHistory"`
}

type SyncPushRequest struct {
	Opponents []Opponent `json:"opponents"`
}

type SyncPushResponse struct {
	Applied int `json:"applied"`
	Ignored int `json:"ignored"`
}

type EntityCountsRaw struct {
	Inserted int `json:"inserted"`
	Updated  int `json:"updated"`
	Ignored  int `json:"ignored"`
}

type SyncPushResponseRaw struct {
	Opponents EntityCountsRaw `json:"opponents"`
}

// Deep analysis models

type DriftBucket struct {
	Sessions        int     `json:"sessions"`
	Matches         int     `json:"matches"`
	AvgRushingIndex float64 `json:"avgRushingIndex"`
	AvgComposure    float64 `json:"avgComposure"`
	WinRate         float64 `json:"winRate"`
}

type MatchVsClassDrift struct {
	Class             DriftBucket `json:"class"`
	Match             DriftBucket `json:"match"`
	DeltaRushingIndex float64     `json:"deltaRushingIndex"`
	DeltaComposure    float64     `json:"deltaComposure"`
}

type ComposureBucket struct {
	WinRate         float64 `json:"winRate"`
	AvgRushingIndex float64 `json:"avgRushingIndex"`
	AvgComposure    float64 `json:"avgComposure"`
	Sessions        int     `json:"sessions"`
	Matches         int     `json:"matches"`
}

type ComposureThresholds struct {
	Low  ComposureBucket `json:"low"`
	Mid  ComposureBucket `json:"mid"`
	High ComposureBucket `json:"high"`
}

type FocusBucket struct {
	AvgRushingIndex float64 `json:"avgRushingIndex"`
	WinRate         float64 `json:"winRate"`
	Sessions        int     `json:"sessions"`
	Matches         int     `json:"matches"`
}

type FocusAdherence struct {
	Yes     FocusBucket `json:"yes"`
	Partial FocusBucket `json:"partial"`
	No      FocusBucket `json:"no"`
}

type DeepTrendPoint struct {
	BucketStartDate time.Time `json:"bucketStartDate"`
	Value           float64   `json:"value"`
	Sessions        int       `json:"sessions"`
}

type OpponentShift struct {
	OpponentName       string  `json:"opponentName"`
	Matches            int     `json:"matches"`
	AvgRushingIndex    float64 `json:"avgRushingIndex"`
	AvgComposure       float64 `json:"avgComposure"`
	AvgSetDifferential float64 `json:"avgSetDifferential"`
	RushingSlope       float64 `json:"rushingSlope"`
	ComposureSlope     float64 `json:"composureSlope"`
}

type VolatilityPoint struct {
	WeekStartDate   time.Time `json:"weekStartDate"`
	ComposureStdDev float64   `json:"composureStdDev"`
	RushingStdDev   float64   `json:"rushingStdDev"`
	Sessions        int       `json:"sessions"`
}

type ClutchIndicator struct {
	ClutchMatches           int     `json:"clutchMatches"`
	ClutchMatchesWithResult int     `json:"clutchMatchesWithResult"`
	WinRate                 float64 `json:"winRate"`
}

type FatigueSignal struct {
	AdjacentDayPairs         int      `json:"adjacentDayPairs"`
	AvgNextDayRushingDelta   float64  `json:"avgNextDayRushingDelta"`
	AvgNextDayComposureDelta float64  `json:"avgNextDayComposureDelta"`
	WeekendPairs             int      `json:"weekendPairs"`
	SaturdayToSundayRushing  *float64 `json:"saturdayToSundayRushing"`
}

type DeepAnalysisResponse struct {
	MatchVsClassBehavioralDrift MatchVsClassDrift   `json:"matchVsClassBehavioralDrift"`
	ComposureThresholdAnalysis  ComposureThresholds `json:"composureThresholdAnalysis"`
	FocusAdherenceImpact        FocusAdherence      `json:"focusAdherenceImpact"`
	RallyDensityTrend           []DeepTrendPoint    `json:"rallyDensityTrend"`
	DirectionChangesTrend       []DeepTrendPoint    `json:"directionChangesTrend"`
	SetDifferentialTrend        []DeepTrendPoint    `json:"setDifferentialTrend"`
	OpponentBehavioralShift     []OpponentShift     `json:"opponentBehavioralShift"`
	WeeklyVolatility            []VolatilityPoint   `json:"weeklyVolatility"`
	ClutchIndicator             ClutchIndicator     `json:"clutchIndicator"`
	FatigueSignal               FatigueSignal       `json:"fatigueSignal"`
}
