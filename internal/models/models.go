package models

import "time"

type Health struct {
	OK bool `json:"ok"`
}

type OverviewResponse struct {
	GeneratedAt     time.Time       `json:"generatedAt"`
	TotalSessions   int             `json:"totalSessions"`
	WinRate         float64         `json:"winRate"`
	AvgSessionScore float64         `json:"avgSessionScore"`
	RecentSessions  []SessionDigest `json:"recentSessions"`
}

type SessionDigest struct {
	ID          string    `json:"id"`
	StartedAt   time.Time `json:"startedAt"`
	OpponentID  string    `json:"opponentId"`
	Opponent    string    `json:"opponent"`
	Result      string    `json:"result"`
	OverallRate float64   `json:"overallRate"`
}

type TrendPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type TrendSeries struct {
	Metric string       `json:"metric"`
	Points []TrendPoint `json:"points"`
}

type CorrelationItem struct {
	Label       string   `json:"label"`
	Coefficient *float64 `json:"coefficient"`
	SampleSize  int      `json:"sampleSize"`
}

type Opponent struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	DominantHand string    `json:"dominantHand,omitempty"`
	PlayStyle    string    `json:"playStyle,omitempty"`
	Notes        string    `json:"notes,omitempty"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type OpponentAnalysis struct {
	Opponent    Opponent        `json:"opponent"`
	LastMatches []SessionDigest `json:"lastMatches"`
	WinRate     float64         `json:"winRate"`
}

type SyncPushRequest struct {
	Opponents []Opponent `json:"opponents"`
}

type SyncPushResponse struct {
	Applied int `json:"applied"`
	Ignored int `json:"ignored"`
}
