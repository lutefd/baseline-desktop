package app

import (
	"context"
	"fmt"
	"time"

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
	client, err := httpclient.New(baseURL, token)
	if err != nil {
		return ConnectionResult{}, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 12*time.Second)
	defer cancel()

	if err := client.Healthz(ctx); err != nil {
		return ConnectionResult{OK: false, Message: "health check failed"}, err
	}
	var opponents []models.Opponent
	if err := client.GetJSON(ctx, "/v1/opponents", true, &opponents); err != nil {
		return ConnectionResult{OK: false, Message: "authenticated request failed"}, err
	}
	return ConnectionResult{OK: true, Message: fmt.Sprintf("Connected (%d opponents)", len(opponents))}, nil
}

func (a *App) FetchOverview() (models.OverviewResponse, error) {
	return fetchWithCache[models.OverviewResponse](a, "/v1/analysis/overview", "overview")
}

func (a *App) FetchTrends() ([]models.TrendSeries, error) {
	return fetchWithCache[[]models.TrendSeries](a, "/v1/analysis/trends", "trends")
}

func (a *App) FetchCorrelations() ([]models.CorrelationItem, error) {
	return fetchWithCache[[]models.CorrelationItem](a, "/v1/analysis/correlations", "correlations")
}

func (a *App) FetchOpponents() ([]models.Opponent, error) {
	return fetchWithCache[[]models.Opponent](a, "/v1/opponents", "opponents")
}

func (a *App) FetchOpponentDetail(id string) (models.OpponentAnalysis, error) {
	return fetchWithCache[models.OpponentAnalysis](a, "/v1/analysis/opponents/"+id, "opponent-"+id)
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
	opponent.UpdatedAt = time.Now().UTC()
	payload := models.SyncPushRequest{Opponents: []models.Opponent{opponent}}

	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	var out models.SyncPushResponse
	if err := client.PostJSON(ctx, "/v1/sync/push", true, payload, &out); err != nil {
		return models.SyncPushResponse{}, err
	}
	_ = a.cache.Save(cfg.BaseURL, "opponents", []models.Opponent{})
	return out, nil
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
