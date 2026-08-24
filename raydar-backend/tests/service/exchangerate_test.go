package service_test

import (
	"context"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock ExchangeRateProvider ---

type mockExchangeRateProvider struct {
	fetchAllRates []domain.ExchangeRate
	fetchAllErr   *domain.ProviderError
	fetchAllCount atomic.Int32
	fetchAllDelay time.Duration
	fetchAllFunc  func(ctx context.Context) ([]domain.ExchangeRate, *domain.ProviderError)
}

func (m *mockExchangeRateProvider) Name() string { return "mock" }

func (m *mockExchangeRateProvider) GetCurrentRate(_ context.Context, _, _ string) (*domain.ExchangeRate, *domain.ProviderError) {
	return nil, nil
}

func (m *mockExchangeRateProvider) GetBatchRates(_ context.Context, _ [][2]string) ([]domain.ExchangeRate, *domain.ProviderError) {
	return nil, nil
}

func (m *mockExchangeRateProvider) FetchAllRates(ctx context.Context) ([]domain.ExchangeRate, *domain.ProviderError) {
	m.fetchAllCount.Add(1)
	if m.fetchAllDelay > 0 {
		time.Sleep(m.fetchAllDelay)
	}
	if m.fetchAllFunc != nil {
		return m.fetchAllFunc(ctx)
	}
	if m.fetchAllErr != nil {
		return nil, m.fetchAllErr
	}
	return m.fetchAllRates, nil
}

// --- Mock RateCache ---

type mockRateCache struct {
	mu     sync.RWMutex
	store  map[string]*domain.ExchangeRate
	getErr error
	setErr error
}

func newMockRateCache() *mockRateCache {
	return &mockRateCache{store: make(map[string]*domain.ExchangeRate)}
}

func (c *mockRateCache) Get(_ context.Context, from, to string) (*domain.ExchangeRate, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.getErr != nil {
		return nil, c.getErr
	}
	key := fmt.Sprintf("%s:%s", from, to)
	return c.store[key], nil
}

func (c *mockRateCache) SetBatch(_ context.Context, rates []domain.ExchangeRate, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.setErr != nil {
		return c.setErr
	}
	for i := range rates {
		key := fmt.Sprintf("%s:%s", rates[i].From, rates[i].To)
		c.store[key] = &rates[i]
	}
	return nil
}

// --- Helpers ---

func defaultRates() []domain.ExchangeRate {
	now := time.Now()
	return []domain.ExchangeRate{
		{From: "USD", To: "EUR", Rate: 0.85, Source: "mock", FetchedAt: now, ValidUntil: now.Add(time.Hour)},
		{From: "USD", To: "GBP", Rate: 0.73, Source: "mock", FetchedAt: now, ValidUntil: now.Add(time.Hour)},
		{From: "USD", To: "KES", Rate: 153.50, Source: "mock", FetchedAt: now, ValidUntil: now.Add(time.Hour)},
		{From: "USD", To: "NGN", Rate: 780.0, Source: "mock", FetchedAt: now, ValidUntil: now.Add(time.Hour)},
	}
}

func newTestService(prov *mockExchangeRateProvider, cache *mockRateCache) *service.ExchangeRateService {
	return service.NewExchangeRateService(prov, cache, 24*time.Hour, discardLogger())
}

// --- Tests ---

func TestConvert_SameCurrency(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	result := svc.Convert(t.Context(), decimal.NewFromFloat(100.0), "USD", "USD", 2)
	if result == nil {
		t.Fatal("expected result, got nil")
		return
	}
	if result.ConvertedAmount.InexactFloat64() != 100.0 {
		t.Errorf("ConvertedAmount = %v, want 100.0", result.ConvertedAmount)
	}
	if result.Rate != 1.0 {
		t.Errorf("Rate = %v, want 1.0", result.Rate)
	}
	if prov.fetchAllCount.Load() != 0 {
		t.Errorf("FetchAllRates called %d times, want 0", prov.fetchAllCount.Load())
	}
}

func TestConvert_CacheHit(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	cache.store["USD:EUR"] = &domain.ExchangeRate{From: "USD", To: "EUR", Rate: 0.85}
	svc := newTestService(prov, cache)

	result := svc.Convert(t.Context(), decimal.NewFromFloat(100.0), "USD", "EUR", 2)
	if result == nil {
		t.Fatal("expected result, got nil")
		return
	}
	if result.ConvertedAmount.InexactFloat64() != 85.0 {
		t.Errorf("ConvertedAmount = %v, want 85.0", result.ConvertedAmount)
	}
	if result.Rate != 0.85 {
		t.Errorf("Rate = %v, want 0.85", result.Rate)
	}
	if prov.fetchAllCount.Load() != 0 {
		t.Errorf("FetchAllRates called %d times, want 0", prov.fetchAllCount.Load())
	}
}

func TestConvert_CacheHit_CrossRate(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	cache.store["USD:KES"] = &domain.ExchangeRate{From: "USD", To: "KES", Rate: 153.50}
	cache.store["USD:EUR"] = &domain.ExchangeRate{From: "USD", To: "EUR", Rate: 0.85}
	svc := newTestService(prov, cache)

	result := svc.Convert(t.Context(), decimal.NewFromFloat(1000.0), "KES", "EUR", 2)
	if result == nil {
		t.Fatal("expected result, got nil")
		return
	}

	expectedRate := 0.85 / 153.50
	if math.Abs(result.Rate-expectedRate) > 1e-10 {
		t.Errorf("Rate = %v, want %v", result.Rate, expectedRate)
	}

	expectedAmount := math.Round(1000.0*expectedRate*100) / 100
	if math.Abs(result.ConvertedAmount.InexactFloat64()-expectedAmount) > 1e-6 {
		t.Errorf("ConvertedAmount = %v, want %v", result.ConvertedAmount, expectedAmount)
	}
	if prov.fetchAllCount.Load() != 0 {
		t.Errorf("FetchAllRates called %d times, want 0", prov.fetchAllCount.Load())
	}
}

func TestConvert_CacheMiss(t *testing.T) {
	prov := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	result := svc.Convert(t.Context(), decimal.NewFromFloat(100.0), "USD", "EUR", 2)
	if result == nil {
		t.Fatal("expected result, got nil")
		return
	}
	if result.ConvertedAmount.InexactFloat64() != 85.0 {
		t.Errorf("ConvertedAmount = %v, want 85.0", result.ConvertedAmount)
	}
	if prov.fetchAllCount.Load() != 1 {
		t.Errorf("FetchAllRates called %d times, want 1", prov.fetchAllCount.Load())
	}
}

func TestConvert_ProviderUnavailable_ReturnsNil(t *testing.T) {
	prov := &mockExchangeRateProvider{
		fetchAllErr: domain.NewUnavailableError("mock", "FetchAllRates", fmt.Errorf("timeout")),
	}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	result := svc.Convert(t.Context(), decimal.NewFromFloat(100.0), "USD", "EUR", 2)
	if result != nil {
		t.Errorf("expected nil, got %+v", result)
	}
}

func TestConvert_CacheError_FallsToProvider(t *testing.T) {
	prov := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	cache.getErr = fmt.Errorf("redis connection refused")
	svc := newTestService(prov, cache)

	// Cache GET fails → lookupCrossRate returns nil → refreshCache called → cache GET still fails on retry
	// → in-memory fallback computes the rate from fetched provider data.
	result := svc.Convert(t.Context(), decimal.NewFromFloat(100.0), "USD", "EUR", 2)
	if result == nil {
		t.Fatal("expected result from in-memory fallback, got nil")
		return
	}
	if result.ConvertedAmount.InexactFloat64() != 85.0 {
		t.Errorf("ConvertedAmount = %v, want 85.0", result.ConvertedAmount)
	}
	if prov.fetchAllCount.Load() != 1 {
		t.Errorf("FetchAllRates called %d times, want 1", prov.fetchAllCount.Load())
	}
}

func TestConvert_CacheGetError_SetWorks(t *testing.T) {
	// Simulate: first cache.Get fails, refreshCache is called, then cache.Get works after SetBatch populates it.
	prov := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := &failOnceThenSucceedCache{
		inner:     newMockRateCache(),
		failCount: 1, // fail first Get (getUSDRate("EUR")), then succeed after SetBatch populates cache
	}
	svc := service.NewExchangeRateService(prov, cache, 24*time.Hour, discardLogger())

	result := svc.Convert(t.Context(), decimal.NewFromFloat(100.0), "USD", "EUR", 2)
	if result == nil {
		t.Fatal("expected result, got nil")
		return
	}
	if result.ConvertedAmount.InexactFloat64() != 85.0 {
		t.Errorf("ConvertedAmount = %v, want 85.0", result.ConvertedAmount)
	}
}

// failOnceThenSucceedCache fails Get for the first N calls, then delegates to inner.
type failOnceThenSucceedCache struct {
	inner     *mockRateCache
	calls     int
	failCount int
}

func (c *failOnceThenSucceedCache) Get(ctx context.Context, from, to string) (*domain.ExchangeRate, error) {
	c.calls++
	if c.calls <= c.failCount {
		return nil, fmt.Errorf("transient redis error")
	}
	return c.inner.Get(ctx, from, to)
}

func (c *failOnceThenSucceedCache) SetBatch(ctx context.Context, rates []domain.ExchangeRate, ttl time.Duration) error {
	return c.inner.SetBatch(ctx, rates, ttl)
}

func TestConvert_CacheSetFails_UsesInMemoryRates(t *testing.T) {
	prov := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	cache.setErr = fmt.Errorf("redis write error")
	svc := newTestService(prov, cache)

	// Cache is empty, SetBatch fails → in-memory fallback computes the cross-rate.
	result := svc.Convert(t.Context(), decimal.NewFromFloat(1000.0), "KES", "EUR", 2)
	if result == nil {
		t.Fatal("expected result from in-memory fallback, got nil")
		return
	}

	expectedRate := 0.85 / 153.50
	if math.Abs(result.Rate-expectedRate) > 1e-10 {
		t.Errorf("Rate = %v, want %v", result.Rate, expectedRate)
	}

	expectedAmount := math.Round(1000.0*expectedRate*100) / 100
	if math.Abs(result.ConvertedAmount.InexactFloat64()-expectedAmount) > 1e-6 {
		t.Errorf("ConvertedAmount = %v, want %v", result.ConvertedAmount, expectedAmount)
	}
	if prov.fetchAllCount.Load() != 1 {
		t.Errorf("FetchAllRates called %d times, want 1", prov.fetchAllCount.Load())
	}
}

func TestConvertBatch_GroupsBySourceCurrency(t *testing.T) {
	prov := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	items := []service.ConvertBatchItem{
		{Amount: decimal.NewFromInt(100), Currency: "KES"},
		{Amount: decimal.NewFromInt(200), Currency: "KES"},
		{Amount: decimal.NewFromInt(300), Currency: "GBP"},
		{Amount: decimal.NewFromInt(400), Currency: "KES"},
		{Amount: decimal.NewFromInt(500), Currency: "GBP"},
	}

	results := svc.ConvertBatch(t.Context(), items, "EUR", 2)
	if len(results) != 5 {
		t.Fatalf("got %d results, want 5", len(results))
	}

	// All should be non-nil
	for i, r := range results {
		if r == nil {
			t.Errorf("results[%d] is nil", i)
		}
	}

	// Provider should be called at most once (first cache miss triggers FetchAllRates)
	if prov.fetchAllCount.Load() != 1 {
		t.Errorf("FetchAllRates called %d times, want 1", prov.fetchAllCount.Load())
	}

	// Verify KES→EUR rate is consistent
	expectedKESRate := 0.85 / 153.50
	if math.Abs(results[0].Rate-expectedKESRate) > 1e-10 {
		t.Errorf("KES→EUR rate = %v, want %v", results[0].Rate, expectedKESRate)
	}

	// Verify GBP→EUR rate
	expectedGBPRate := 0.85 / 0.73
	if math.Abs(results[2].Rate-expectedGBPRate) > 1e-10 {
		t.Errorf("GBP→EUR rate = %v, want %v", results[2].Rate, expectedGBPRate)
	}
}

func TestConvertBatch_PartialFailure(t *testing.T) {
	// Provider returns rates that don't include JPY
	prov := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	items := []service.ConvertBatchItem{
		{Amount: decimal.NewFromInt(100), Currency: "KES"},
		{Amount: decimal.NewFromInt(200), Currency: "JPY"}, // not in provider rates
	}

	results := svc.ConvertBatch(t.Context(), items, "EUR", 2)
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}

	if results[0] == nil {
		t.Error("results[0] should not be nil (KES→EUR)")
	}
	if results[1] != nil {
		t.Errorf("results[1] should be nil (JPY unavailable), got %+v", results[1])
	}
}

func TestConvertBatch_Empty(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	results := svc.ConvertBatch(t.Context(), nil, "EUR", 2)
	if len(results) != 0 {
		t.Errorf("got %d results, want 0", len(results))
	}
	if prov.fetchAllCount.Load() != 0 {
		t.Errorf("FetchAllRates called %d times, want 0", prov.fetchAllCount.Load())
	}
}

func TestConvertBatch_SameCurrencySkipsProvider(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	items := []service.ConvertBatchItem{
		{Amount: decimal.NewFromInt(100), Currency: "EUR"},
		{Amount: decimal.NewFromInt(200), Currency: "EUR"},
	}

	results := svc.ConvertBatch(t.Context(), items, "EUR", 2)
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].ConvertedAmount.InexactFloat64() != 100.0 {
		t.Errorf("results[0].ConvertedAmount = %v, want 100.0", results[0].ConvertedAmount)
	}
	if results[1].ConvertedAmount.InexactFloat64() != 200.0 {
		t.Errorf("results[1].ConvertedAmount = %v, want 200.0", results[1].ConvertedAmount)
	}
	if prov.fetchAllCount.Load() != 0 {
		t.Errorf("FetchAllRates called %d times, want 0", prov.fetchAllCount.Load())
	}
}

// TestConvertBatch_SameCurrencyRoundsToTargetDecimalPlaces guards against the
// same-currency shortcut skipping money.Convert's rounding: an amount with
// more precision than the currency's decimal places must round (half-up),
// not truncate, so it matches what the cross-currency path would produce.
func TestConvertBatch_SameCurrencyRoundsToTargetDecimalPlaces(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	items := []service.ConvertBatchItem{
		{Amount: decimal.NewFromFloat(10.005), Currency: "EUR"},
	}

	results := svc.ConvertBatch(t.Context(), items, "EUR", 2)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	want := decimal.NewFromFloat(10.01)
	if !results[0].ConvertedAmount.Equal(want) {
		t.Errorf("ConvertedAmount = %v, want %v (rounded, not truncated)", results[0].ConvertedAmount, want)
	}
}

func TestConcurrentConvert_SingleFlight(t *testing.T) {
	prov := &mockExchangeRateProvider{
		fetchAllRates: defaultRates(),
		fetchAllDelay: 50 * time.Millisecond,
	}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	const n = 50
	results := make([]*service.ConvertResult, n)
	var wg sync.WaitGroup
	wg.Add(n)
	start := make(chan struct{})

	for i := range n {
		go func() {
			defer wg.Done()
			<-start
			results[i] = svc.Convert(context.Background(), decimal.NewFromInt(100), "KES", "EUR", 2)
		}()
	}
	close(start)
	wg.Wait()

	if got := prov.fetchAllCount.Load(); got != 1 {
		t.Errorf("FetchAllRates called %d times, want 1", got)
	}

	expectedRate := 0.85 / 153.50
	for i, r := range results {
		if r == nil {
			t.Errorf("results[%d] is nil", i)
			continue
		}
		if math.Abs(r.Rate-expectedRate) > 1e-10 {
			t.Errorf("results[%d].Rate = %v, want %v", i, r.Rate, expectedRate)
		}
	}
}

func TestConcurrentConvert_CallerCancelledDoesNotBreakOthers(t *testing.T) {
	prov := &mockExchangeRateProvider{
		fetchAllFunc: func(ctx context.Context) ([]domain.ExchangeRate, *domain.ProviderError) {
			if ctx.Err() != nil {
				return nil, domain.NewUnavailableError("mock", "FetchAllRates", ctx.Err())
			}
			return defaultRates(), nil
		},
	}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	result := svc.Convert(ctx, decimal.NewFromInt(100), "KES", "EUR", 2)
	if result == nil {
		t.Fatal("expected result even with cancelled caller context, got nil")
		return
	}
}

func TestRatesTo_SameCurrencyIsOne(t *testing.T) {
	prov := &mockExchangeRateProvider{}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	rates := svc.RatesTo(t.Context(), "USD", []string{"USD"})
	if got := rates["USD"]; !got.Equal(decimal.NewFromInt(1)) {
		t.Errorf("rates[USD] = %v, want 1", got)
	}
}

func TestRatesTo_MissingRateOmitted(t *testing.T) {
	prov := &mockExchangeRateProvider{fetchAllErr: domain.NewUnavailableError("mock", "FetchAllRates", fmt.Errorf("down"))}
	cache := newMockRateCache()
	svc := newTestService(prov, cache)

	rates := svc.RatesTo(t.Context(), "USD", []string{"EUR"})
	if _, ok := rates["EUR"]; ok {
		t.Errorf("rates[EUR] present, want omitted when rate unavailable")
	}
}
