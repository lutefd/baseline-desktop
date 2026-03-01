package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lutefd/baseline-desktop/internal/cache"
	"github.com/lutefd/baseline-desktop/internal/config"
	"github.com/lutefd/baseline-desktop/internal/httpclient"
	"github.com/lutefd/baseline-desktop/internal/models"
)

type App struct {
	ctx        context.Context
	config     *config.Store
	tokenStore config.TokenStore
	cache      *cache.Store
}

type ConnectionResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type Settings struct {
	BaseURL  string `json:"baseUrl"`
	HasToken bool   `json:"hasToken"`
}

func New() (*App, error) {
	cfgStore, err := config.NewStore()
	if err != nil {
		return nil, err
	}
	cacheStore, err := cache.NewStore()
	if err != nil {
		return nil, err
	}
	return &App{config: cfgStore, tokenStore: config.NewTokenStore(), cache: cacheStore}, nil
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) GetSettings() (Settings, error) {
	cfg, err := a.config.Load()
	if err != nil {
		return Settings{}, err
	}
	_, err = a.tokenStore.Load()
	hasToken := err == nil
	if err != nil && err != config.ErrTokenNotFound {
		return Settings{}, err
	}
	return Settings{BaseURL: cfg.BaseURL, HasToken: hasToken}, nil
}

func (a *App) SaveSettings(baseURL, token string) error {
	baseURL = strings.TrimSpace(baseURL)
	token = strings.TrimSpace(token)
	if err := a.config.Save(config.Config{BaseURL: baseURL}); err != nil {
		return err
	}
	if token != "" {
		if err := a.tokenStore.Save(token); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) TestConnection(baseURL, token string) (ConnectionResult, error) {
	baseURL = strings.TrimSpace(baseURL)
	token = strings.TrimSpace(token)
	client, err := httpclient.New(baseURL, token)
	if err != nil {
		return ConnectionResult{OK: false, Message: err.Error()}, nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 12*time.Second)
	defer cancel()

	opponents, err := fetchOpponentsRemote(ctx, client)
	if err != nil {
		if healthErr := client.Healthz(ctx); healthErr == nil {
			return ConnectionResult{OK: false, Message: "token rejected for /v1/opponents"}, nil
		}
		return ConnectionResult{OK: false, Message: fmt.Sprintf("unable to reach API: %v", err)}, nil
	}
	return ConnectionResult{OK: true, Message: fmt.Sprintf("Connected (%d opponents)", len(opponents))}, nil
}

func (a *App) FetchOverview() (models.OverviewResponse, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return models.OverviewResponse{}, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return models.OverviewResponse{}, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	var raw models.OverviewResponseRaw
	if err := client.GetJSON(ctx, "/v1/analysis/overview", true, &raw); err == nil {
		totalSessions := fetchSessionCountRemote(ctx, client)
		out := mapOverview(raw, totalSessions)
		_ = a.cache.Save(cfg.BaseURL, "overview", out)
		return out, nil
	}

	var cached models.OverviewResponse
	if _, cacheErr := a.cache.Load(cfg.BaseURL, "overview", &cached); cacheErr == nil {
		return cached, nil
	}
	return models.OverviewResponse{}, fmt.Errorf("network request and cache fallback failed for overview")
}

func (a *App) FetchTrends() ([]models.TrendSeries, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return nil, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	var raw models.TrendsResponseRaw
	if err := client.GetJSON(ctx, "/v1/analysis/trends", true, &raw); err == nil {
		out := mapTrends(raw)
		_ = a.cache.Save(cfg.BaseURL, "trends", out)
		return out, nil
	}

	var cached []models.TrendSeries
	if _, cacheErr := a.cache.Load(cfg.BaseURL, "trends", &cached); cacheErr == nil {
		return cached, nil
	}
	return nil, fmt.Errorf("network request and cache fallback failed for trends")
}

func (a *App) FetchCorrelations() ([]models.CorrelationItem, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return nil, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	var raw models.CorrelationsResponseRaw
	if err := client.GetJSON(ctx, "/v1/analysis/correlations", true, &raw); err == nil {
		out := []models.CorrelationItem{
			{Label: "Composure vs Win", Coefficient: raw.ComposureVsWin},
			{Label: "Rushing vs Win", Coefficient: raw.RushingVsWin},
			{Label: "Focus vs Rushing", Coefficient: raw.FollowedFocusVsRushing},
			{Label: "Long Rallies vs Win", Coefficient: raw.LongRalliesVsWin},
		}
		_ = a.cache.Save(cfg.BaseURL, "correlations", out)
		return out, nil
	}

	var cached []models.CorrelationItem
	if _, cacheErr := a.cache.Load(cfg.BaseURL, "correlations", &cached); cacheErr == nil {
		return cached, nil
	}
	return nil, fmt.Errorf("network request and cache fallback failed for correlations")
}

func (a *App) FetchOpponents() ([]models.Opponent, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return nil, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	out, err := fetchOpponentsRemote(ctx, client)
	if err == nil {
		_ = a.cache.Save(cfg.BaseURL, "opponents", out)
		return out, nil
	}

	var cached []models.Opponent
	if _, cacheErr := a.cache.Load(cfg.BaseURL, "opponents", &cached); cacheErr == nil {
		return cached, nil
	}
	return nil, fmt.Errorf("network request and cache fallback failed for opponents: %w", err)
}

func (a *App) FetchOpponentDetail(id string) (models.OpponentAnalysis, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return models.OpponentAnalysis{}, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return models.OpponentAnalysis{}, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	opponents, _ := fetchOpponentsRemote(ctx, client)
	opponent := findOpponentByID(opponents, id)

	var raw models.OpponentAnalysisResponseRaw
	if err := client.GetJSON(ctx, "/v1/analysis/opponents/"+id, true, &raw); err == nil {
		out := mapOpponentAnalysis(opponent, raw)
		_ = a.cache.Save(cfg.BaseURL, "opponent-"+id, out)
		return out, nil
	}

	var cached models.OpponentAnalysis
	if _, cacheErr := a.cache.Load(cfg.BaseURL, "opponent-"+id, &cached); cacheErr == nil {
		return cached, nil
	}
	return models.OpponentAnalysis{}, fmt.Errorf("network request and cache fallback failed for opponent detail")
}

func (a *App) FetchSessions() ([]models.Session, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return nil, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()

	sessions, err := fetchSessionsRemote(ctx, client)
	if err == nil {
		_ = a.cache.Save(cfg.BaseURL, "sessions", sessions)
		return sessions, nil
	}

	var cached []models.Session
	if _, cacheErr := a.cache.Load(cfg.BaseURL, "sessions", &cached); cacheErr == nil {
		return cached, nil
	}
	return nil, fmt.Errorf("network request and cache fallback failed for sessions")
}

func (a *App) FetchDeepAnalysis(granularity, from, to string) (models.DeepAnalysisResponse, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return models.DeepAnalysisResponse{}, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return models.DeepAnalysisResponse{}, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()

	endpoint := "/v1/analysis/deep"
	var parts []string
	if granularity != "" {
		parts = append(parts, "granularity="+granularity)
	}
	if from != "" {
		parts = append(parts, "from="+from)
	}
	if to != "" {
		parts = append(parts, "to="+to)
	}
	if len(parts) > 0 {
		endpoint += "?" + strings.Join(parts, "&")
	}

	cacheKey := "deep-" + granularity + "-" + from + "-" + to

	var out models.DeepAnalysisResponse
	if err := client.GetJSON(ctx, endpoint, true, &out); err == nil {
		_ = a.cache.Save(cfg.BaseURL, cacheKey, out)
		return out, nil
	}

	var cached models.DeepAnalysisResponse
	if _, cacheErr := a.cache.Load(cfg.BaseURL, cacheKey, &cached); cacheErr == nil {
		return cached, nil
	}
	return models.DeepAnalysisResponse{}, fmt.Errorf("network request and cache fallback failed for deep analysis")
}

func (a *App) SaveOpponent(opponent models.Opponent) (models.SyncPushResponse, error) {
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return models.SyncPushResponse{}, err
	}
	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return models.SyncPushResponse{}, err
	}
	if opponent.ID == "" {
		opponent.ID = uuid.NewString()
	}
	if opponent.IdentityKey == "" {
		opponent.IdentityKey = opponent.ID
	}

	// Keep identity key immutable on edits. If an opponent exists with this id,
	// always preserve the stored identity key.
	ctxForLookup := a.ctx
	if ctxForLookup == nil {
		ctxForLookup = context.Background()
	}
	lookupCtx, lookupCancel := context.WithTimeout(ctxForLookup, 10*time.Second)
	defer lookupCancel()
	if existing, err := fetchOpponentsRemote(lookupCtx, client); err == nil {
		for _, item := range existing {
			if item.ID == opponent.ID && item.IdentityKey != "" {
				opponent.IdentityKey = item.IdentityKey
				break
			}
		}
	}

	opponent.UpdatedAt = time.Now().UTC()
	payload := models.SyncPushRequest{Opponents: []models.Opponent{opponent}}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	var raw models.SyncPushResponseRaw
	if err := client.PostJSON(ctx, "/v1/sync/push", true, payload, &raw); err != nil {
		return models.SyncPushResponse{}, err
	}
	_ = a.cache.Save(cfg.BaseURL, "opponents", []models.Opponent{})
	return models.SyncPushResponse{
		Applied: raw.Opponents.Inserted + raw.Opponents.Updated,
		Ignored: raw.Opponents.Ignored,
	}, nil
}

func fetchWithCache[T any](a *App, endpoint, key string) (T, error) {
	var zero T
	cfg, token, err := a.loadClientConfig()
	if err != nil {
		return zero, err
	}

	client, err := httpclient.New(cfg.BaseURL, token)
	if err != nil {
		return zero, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	var out T
	if err := client.GetJSON(ctx, endpoint, true, &out); err == nil {
		_ = a.cache.Save(cfg.BaseURL, key, out)
		return out, nil
	}

	if _, cacheErr := a.cache.Load(cfg.BaseURL, key, &out); cacheErr == nil {
		return out, nil
	}
	return zero, fmt.Errorf("network request and cache fallback failed for %s", key)
}

func (a *App) loadClientConfig() (config.Config, string, error) {
	cfg, err := a.config.Load()
	if err != nil {
		return config.Config{}, "", err
	}
	if cfg.BaseURL == "" {
		return config.Config{}, "", fmt.Errorf("base url is not configured")
	}
	token, err := a.tokenStore.Load()
	if err != nil {
		return config.Config{}, "", err
	}
	return cfg, token, nil
}

func fetchOpponentsRemote(ctx context.Context, client *httpclient.Client) ([]models.Opponent, error) {
	body, err := client.GetRaw(ctx, "/v1/opponents", true)
	if err != nil {
		return nil, err
	}

	// Baseline deployments may return a bare array or an envelope object.
	var list []models.Opponent
	if err := json.Unmarshal(body, &list); err == nil {
		return list, nil
	}

	var wrappedOpponents struct {
		Opponents []models.Opponent `json:"opponents"`
	}
	if err := json.Unmarshal(body, &wrappedOpponents); err == nil && wrappedOpponents.Opponents != nil {
		return wrappedOpponents.Opponents, nil
	}

	var wrappedData struct {
		Data []models.Opponent `json:"data"`
	}
	if err := json.Unmarshal(body, &wrappedData); err == nil && wrappedData.Data != nil {
		return wrappedData.Data, nil
	}

	return nil, fmt.Errorf("decode response /v1/opponents: unsupported payload shape")
}

func fetchSessionsRemote(ctx context.Context, client *httpclient.Client) ([]models.Session, error) {
	body, err := client.GetRaw(ctx, "/v1/sessions", true)
	if err != nil {
		return nil, err
	}

	var wrapped struct {
		Sessions []models.Session `json:"sessions"`
	}
	if err := json.Unmarshal(body, &wrapped); err == nil && wrapped.Sessions != nil {
		return wrapped.Sessions, nil
	}

	var bare []models.Session
	if err := json.Unmarshal(body, &bare); err == nil {
		return bare, nil
	}

	return nil, fmt.Errorf("decode response /v1/sessions: unsupported payload shape")
}

func fetchSessionCountRemote(ctx context.Context, client *httpclient.Client) int {
	sessions, err := fetchSessionsRemote(ctx, client)
	if err != nil {
		return 0
	}
	return len(sessions)
}

func mapOverview(raw models.OverviewResponseRaw, totalSessions int) models.OverviewResponse {
	recent := make([]models.SessionDigest, 0, len(raw.RecentSessions))
	for _, item := range raw.RecentSessions {
		opponentID := ""
		if item.OpponentID != nil {
			opponentID = *item.OpponentID
		}
		result := "session"
		if item.IsMatchWin != nil {
			if *item.IsMatchWin {
				result = "win"
			} else {
				result = "loss"
			}
		}
		recent = append(recent, models.SessionDigest{
			ID:              item.ID,
			StartedAt:       item.Date,
			OpponentID:      opponentID,
			Opponent:        item.SessionName,
			SessionName:     item.SessionName,
			Result:          result,
			SetDifferential: 0,
			Composure:       item.Composure,
			RushingIndex:    0,
			OverallRate:     float64(item.Composure),
		})
	}
	return models.OverviewResponse{
		GeneratedAt:     time.Now().UTC(),
		TotalSessions:   totalSessions,
		TotalMatches:    raw.TotalMatches,
		WinRate:         raw.WinRate,
		AvgRushingIndex: raw.AvgRushingIndex,
		AvgSessionScore: raw.AvgComposure,
		ComposureSlope:  raw.ImprovementSlopeComposure,
		RushingSlope:    raw.ImprovementSlopeRushing,
		RecentSessions:  recent,
	}
}

func mapTrends(raw models.TrendsResponseRaw) []models.TrendSeries {
	composure := models.TrendSeries{Metric: "Composure", Points: []models.TrendPoint{}}
	rushing := models.TrendSeries{Metric: "Rushed Shots", Points: []models.TrendPoint{}}
	winRate := models.TrendSeries{Metric: "Win Rate", Points: []models.TrendPoint{}}

	for _, bucket := range raw.Series {
		date := bucket.BucketStartDate.Format(time.RFC3339)
		composure.Points = append(composure.Points, models.TrendPoint{Date: date, Value: bucket.AvgComposure})
		rushing.Points = append(rushing.Points, models.TrendPoint{Date: date, Value: bucket.AvgRushingIndex})
		winRate.Points = append(winRate.Points, models.TrendPoint{Date: date, Value: bucket.WinRate * 100})
	}

	return []models.TrendSeries{rushing, composure, winRate}
}

func mapOpponentAnalysis(opponent models.Opponent, raw models.OpponentAnalysisResponseRaw) models.OpponentAnalysis {
	lastMatches := make([]models.SessionDigest, 0, len(raw.MatchHistory))
	for _, item := range raw.MatchHistory {
		result := "session"
		if item.IsMatchWin != nil {
			if *item.IsMatchWin {
				result = "win"
			} else {
				result = "loss"
			}
		}
		lastMatches = append(lastMatches, models.SessionDigest{
			ID:              item.SessionID,
			StartedAt:       item.Date,
			OpponentID:      opponent.ID,
			Opponent:        opponent.Name,
			SessionName:     item.SessionName,
			Result:          result,
			SetDifferential: item.SetDifferential,
			Composure:       item.Composure,
			RushingIndex:    item.RushingIndex,
			OverallRate:     item.RushingIndex,
		})
	}
	return models.OpponentAnalysis{
		Opponent:    opponent,
		LastMatches: lastMatches,
		WinRate:     raw.WinRate,
	}
}

func findOpponentByID(list []models.Opponent, id string) models.Opponent {
	for _, item := range list {
		if item.ID == id {
			return item
		}
	}
	return models.Opponent{ID: id, IdentityKey: id, Name: "Opponent"}
}
