package providers

import (
	"context"

	"finz/internal/models"
)

// Broker is the Phase 2 adapter surface for Zerodha Kite Connect Personal
// and INDmoney API sync. Phase 1 ships a no-op registry so holdings stay manual.
type Broker interface {
	Name() string
	SyncHoldings(ctx context.Context) ([]models.Holding, error)
}

type Registry struct {
	brokers map[string]Broker
}

func NewRegistry() *Registry {
	return &Registry{brokers: map[string]Broker{}}
}

func (r *Registry) Register(b Broker) {
	r.brokers[b.Name()] = b
}

func (r *Registry) Get(name string) (Broker, bool) {
	b, ok := r.brokers[name]
	return b, ok
}

func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.brokers))
	for name := range r.brokers {
		out = append(out, name)
	}
	return out
}

// Unimplemented is a placeholder adapter used until live broker credentials exist.
type Unimplemented struct {
	BrokerName string
}

func (u Unimplemented) Name() string { return u.BrokerName }

func (u Unimplemented) SyncHoldings(ctx context.Context) ([]models.Holding, error) {
	return nil, ErrNotConfigured
}

type constError string

func (e constError) Error() string { return string(e) }

const ErrNotConfigured = constError("broker sync is not configured in Phase 1")
