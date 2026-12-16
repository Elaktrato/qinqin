package ai

import (
	"context"
	"errors"
	"time"
)

// Source says whose key a request is sent with (#342).
type Source string

const (
	// SourceOwn: the person's own key (Settings, AI).
	SourceOwn Source = "own"
	// SourceServer: the key the administrator stored for the server.
	SourceServer Source = "server"
)

// ServerAI describes the server's key for a person who may use it: which
// provider and model their requests would go to. Never the key.
type ServerAI struct {
	Provider   string     `json:"provider"`
	Name       string     `json:"name"`
	Model      string     `json:"model"`
	Vision     bool       `json:"vision"`
	Structured Structured `json:"structured"`
	// Speech: the provider can speak (#301), so AI voices may use the key.
	Speech bool `json:"speech"`
}

// BudgetStatus is a person's monthly budget for requests with the server's
// key (#342, aibudget): what they used this month and their limits.
type BudgetStatus struct {
	Month    string      `json:"month"`
	ResetsAt time.Time   `json:"resetsAt"`
	Calls    BudgetMeter `json:"calls"`
	Tokens   BudgetMeter `json:"tokens"`
	// Exhausted names what refuses the next request: "" (nothing), "person"
	// (their own budget) or "total" (the server's monthly total).
	Exhausted string `json:"exhausted"`
}

// BudgetMeter is one limit and its use; Limit 0 is no limit.
type BudgetMeter struct {
	Used  int64 `json:"used"`
	Limit int64 `json:"limit"`
}

// ErrNoServerKey means the administrator stored no usable server key.
var ErrNoServerKey = errors.New("ai: no server key")

// ServerSpec answers the server key's provider and model without decrypting
// anything: ErrNoServerKey when none is stored or it cannot be read with
// the current secret, the registry's error when its provider is gone or
// turned off.
func (s *Service) ServerSpec(ctx context.Context) (ProviderSpec, *ServerKeyInfo, error) {
	if s == nil || s.ServerKey == nil || s.Secret != SecretOK || !s.HasProviders() {
		return ProviderSpec{}, nil, ErrNoServerKey
	}
	info, err := s.ServerKey.Info(ctx)
	if errors.Is(err, ErrNoKey) {
		return ProviderSpec{}, nil, ErrNoServerKey
	}
	if err != nil {
		return ProviderSpec{}, nil, err
	}
	spec, err := s.registry().Lookup(ctx, info.Provider)
	if err != nil {
		return ProviderSpec{}, info, err
	}
	if info.State != KeyOK {
		return spec, info, ErrNoServerKey
	}
	return spec, info, nil
}

// ServerDescription is ServerSpec as the status shows it; ok false when the
// server key cannot be used now.
func (s *Service) ServerDescription(ctx context.Context) (ServerAI, bool, error) {
	spec, info, err := s.ServerSpec(ctx)
	switch {
	case errors.Is(err, ErrNoServerKey), errors.Is(err, ErrUnknownProvider), errors.Is(err, ErrProviderDisabled):
		return ServerAI{}, false, nil
	case err != nil:
		return ServerAI{}, false, err
	}
	return ServerAI{Provider: spec.ID, Name: spec.Name, Model: info.Model, Vision: spec.VisionFor(info.Model),
		Structured: spec.Structured, Speech: spec.Speech != nil}, true, nil
}

// ServerFor resolves a call with the server key: adapter, spec and the
// decrypted credentials (BaseURL and Provider filled in).
func (s *Service) ServerFor(ctx context.Context) (Provider, ProviderSpec, Credentials, error) {
	spec, _, err := s.ServerSpec(ctx)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	adapter, err := s.Adapter(spec)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	creds, provider, err := s.ServerKey.Credentials(ctx)
	if errors.Is(err, ErrNoKey) || errors.Is(err, ErrKeyUndecryptable) {
		return nil, ProviderSpec{}, Credentials{}, ErrNoServerKey
	}
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	if provider != spec.ID { // replaced between the two reads
		return nil, ProviderSpec{}, Credentials{}, ErrNoServerKey
	}
	creds.BaseURL, creds.Provider = spec.BaseURL, spec.ID
	return adapter, spec, creds, nil
}

// ServerSpeakerFor resolves a speech call (#301) with the server key: the
// voice's provider must be the server key's (ErrNoServerKey otherwise) and
// able to speak (ErrNoSpeech). The model is left for the caller.
func (s *Service) ServerSpeakerFor(ctx context.Context, providerID string) (Speaker, ProviderSpec, Credentials, error) {
	spec, _, err := s.ServerSpec(ctx)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	if spec.ID != providerID {
		return nil, ProviderSpec{}, Credentials{}, ErrNoServerKey
	}
	if spec.Speech == nil {
		return nil, ProviderSpec{}, Credentials{}, ErrNoSpeech
	}
	adapter, err := s.Adapter(spec)
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	sp, ok := adapter.(Speaker)
	if !ok {
		return nil, ProviderSpec{}, Credentials{}, ErrNoSpeech
	}
	creds, provider, err := s.ServerKey.Credentials(ctx)
	if errors.Is(err, ErrNoKey) || errors.Is(err, ErrKeyUndecryptable) || (err == nil && provider != spec.ID) {
		return nil, ProviderSpec{}, Credentials{}, ErrNoServerKey
	}
	if err != nil {
		return nil, ProviderSpec{}, Credentials{}, err
	}
	creds.BaseURL, creds.Provider = spec.BaseURL, spec.ID
	return sp, spec, creds, nil
}
