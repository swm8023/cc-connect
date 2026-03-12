package core

import (
	"context"
	"errors"
)

var errRelayDisabled = errors.New("relay module has been removed")

type RelayBinding struct {
	Platform string            `json:"platform"`
	Bots     map[string]string `json:"bots"`
}

type RelayManager struct{}

type RelayRequest struct {
	From       string `json:"from"`
	To         string `json:"to"`
	SessionKey string `json:"session_key"`
	Message    string `json:"message"`
}

type RelayResponse struct {
	Response string `json:"response"`
}

func NewRelayManager(dataDir string) *RelayManager { return nil }
func (rm *RelayManager) RegisterEngine(name string, e *Engine) {}
func (rm *RelayManager) Bind(platform, chatID string, bots map[string]string) {}
func (rm *RelayManager) AddToBind(platform, chatID, projectName string) {}
func (rm *RelayManager) RemoveFromBind(chatID, projectName string) bool { return false }
func (rm *RelayManager) GetBinding(chatID string) *RelayBinding          { return nil }
func (rm *RelayManager) Unbind(chatID string)                            {}
func (rm *RelayManager) HasEngine(name string) bool                      { return false }
func (rm *RelayManager) ListEngineNames() []string                       { return nil }
func (rm *RelayManager) ListBoundBots(chatID, selfProject string) map[string]string {
	return nil
}
func (rm *RelayManager) Send(ctx context.Context, req RelayRequest) (*RelayResponse, error) {
	return nil, errRelayDisabled
}
