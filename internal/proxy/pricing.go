package proxy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

type PricingCache struct {
	mu        sync.RWMutex
	prices    map[string]modelPrice
	apiURL    string
	logger    *zap.Logger
	lastFetch time.Time
	ttl       time.Duration
}

type modelPrice struct {
	InputCost  float64
	OutputCost float64
}

func NewPricingCache(apiURL string, logger *zap.Logger) *PricingCache {
	pc := &PricingCache{
		prices: make(map[string]modelPrice),
		apiURL: apiURL,
		logger: logger,
		ttl:    5 * time.Minute,
	}
	go pc.refresh()
	return pc
}

func (pc *PricingCache) GetCost(provider, model string, promptTokens, completionTokens int) float64 {
	pc.mu.RLock()
	if time.Since(pc.lastFetch) > pc.ttl {
		pc.mu.RUnlock()
		go pc.refresh()
	} else {
		pc.mu.RUnlock()
	}

	pc.mu.RLock()
	defer pc.mu.RUnlock()

	key := provider + "/" + model
	if p, ok := pc.prices[key]; ok {
		return float64(promptTokens)*p.InputCost + float64(completionTokens)*p.OutputCost
	}

	if p, ok := pc.prices[provider+"/*"]; ok {
		return float64(promptTokens)*p.InputCost + float64(completionTokens)*p.OutputCost
	}

	return float64(promptTokens+completionTokens) * 0.00001
}

func (pc *PricingCache) refresh() {
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/pricing", pc.apiURL))
	if err != nil {
		pc.logger.Debug("failed to fetch pricing", zap.Error(err))
		return
	}
	defer resp.Body.Close()

	var data struct {
		Pricing []struct {
			Provider   string  `json:"provider"`
			Model      string  `json:"model"`
			InputCost  float64 `json:"input_cost_per_token"`
			OutputCost float64 `json:"output_cost_per_token"`
		} `json:"pricing"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		pc.logger.Debug("failed to decode pricing", zap.Error(err))
		return
	}

	pc.mu.Lock()
	defer pc.mu.Unlock()
	pc.prices = make(map[string]modelPrice)
	for _, p := range data.Pricing {
		pc.prices[p.Provider+"/"+p.Model] = modelPrice{InputCost: p.InputCost, OutputCost: p.OutputCost}
	}
	pc.lastFetch = time.Now()
	pc.logger.Debug("pricing cache refreshed", zap.Int("models", len(pc.prices)))
}
