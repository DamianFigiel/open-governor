package proxy

import (
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

var DefaultRetryConfig = RetryConfig{
	MaxAttempts: 3,
	BaseDelay:   500 * time.Millisecond,
	MaxDelay:    5 * time.Second,
}

func retryDelay(attempt int, cfg RetryConfig) time.Duration {
	delay := time.Duration(float64(cfg.BaseDelay) * math.Pow(2, float64(attempt)))
	if delay > cfg.MaxDelay {
		delay = cfg.MaxDelay
	}
	return delay
}

type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

type CircuitBreaker struct {
	mu               sync.Mutex
	state            CircuitState
	failureCount     int
	successCount     int
	failureThreshold int
	successThreshold int
	timeout          time.Duration
	lastFailure      time.Time
	logger           *zap.Logger
}

func NewCircuitBreaker(failureThreshold, successThreshold int, timeout time.Duration, logger *zap.Logger) *CircuitBreaker {
	return &CircuitBreaker{
		state:            CircuitClosed,
		failureThreshold: failureThreshold,
		successThreshold: successThreshold,
		timeout:          timeout,
		logger:           logger,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitHalfOpen
			cb.successCount = 0
			cb.logger.Info("circuit breaker moved to half-open")
			return true
		}
		return false
	case CircuitHalfOpen:
		return true
	}
	return false
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount = 0
	if cb.state == CircuitHalfOpen {
		cb.successCount++
		if cb.successCount >= cb.successThreshold {
			cb.state = CircuitClosed
			cb.logger.Info("circuit breaker closed")
		}
	}
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailure = time.Now()

	if cb.failureCount >= cb.failureThreshold {
		cb.state = CircuitOpen
		cb.logger.Warn("circuit breaker opened",
			zap.Int("failures", cb.failureCount),
		)
	}
}

func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

type ProviderCircuitBreakers struct {
	mu       sync.RWMutex
	breakers map[string]*CircuitBreaker
	logger   *zap.Logger
}

func NewProviderCircuitBreakers(logger *zap.Logger) *ProviderCircuitBreakers {
	return &ProviderCircuitBreakers{
		breakers: make(map[string]*CircuitBreaker),
		logger:   logger,
	}
}

func (pcb *ProviderCircuitBreakers) Get(provider string) *CircuitBreaker {
	pcb.mu.RLock()
	cb, ok := pcb.breakers[provider]
	pcb.mu.RUnlock()
	if ok {
		return cb
	}

	pcb.mu.Lock()
	defer pcb.mu.Unlock()
	cb, ok = pcb.breakers[provider]
	if ok {
		return cb
	}
	cb = NewCircuitBreaker(5, 3, 30*time.Second, pcb.logger)
	pcb.breakers[provider] = cb
	return cb
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests ||
		code == http.StatusServiceUnavailable ||
		code == http.StatusGatewayTimeout ||
		code == http.StatusBadGateway
}

func isRetryableError(err error) bool {
	return err != nil
}

type TimeoutConfig struct {
	ConnectTimeout time.Duration
	RequestTimeout time.Duration
}

var ProviderTimeouts = map[string]TimeoutConfig{
	"openai": {
		ConnectTimeout: 5 * time.Second,
		RequestTimeout: 60 * time.Second,
	},
	"anthropic": {
		ConnectTimeout: 5 * time.Second,
		RequestTimeout: 60 * time.Second,
	},
	"google": {
		ConnectTimeout: 5 * time.Second,
		RequestTimeout: 60 * time.Second,
	},
}

func GetProviderTimeout(provider string) TimeoutConfig {
	if tc, ok := ProviderTimeouts[provider]; ok {
		return tc
	}
	return TimeoutConfig{
		ConnectTimeout: 5 * time.Second,
		RequestTimeout: 30 * time.Second,
	}
}

func CircuitBreakerMiddleware(pcb *ProviderCircuitBreakers) func(provider string) error {
	return func(provider string) error {
		cb := pcb.Get(provider)
		if !cb.Allow() {
			return fmt.Errorf("circuit breaker open for provider %s", provider)
		}
		return nil
	}
}
