package core

import (
	"context"
	"errors"
	"sync"
)

var errTTSDisabled = errors.New("tts module has been removed")

type TextToSpeech interface {
	Synthesize(ctx context.Context, text string, opts TTSSynthesisOpts) (audio []byte, format string, err error)
}

type TTSSynthesisOpts struct {
	Voice string
}

type TTSCfg struct {
	Enabled    bool
	Provider   string
	Voice      string
	TTS        TextToSpeech
	MaxTextLen int

	mu      sync.RWMutex
	ttsMode string
}

func (c *TTSCfg) GetTTSMode() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ttsMode == "" {
		return "voice_only"
	}
	return c.ttsMode
}

func (c *TTSCfg) SetTTSMode(mode string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ttsMode = mode
}

type QwenTTS struct{}
type OpenAITTS struct{}

func NewQwenTTS(apiKey, baseURL, model string, client any) *QwenTTS { return nil }
func NewOpenAITTS(apiKey, baseURL, model string, client any) *OpenAITTS {
	return nil
}

func (q *QwenTTS) Synthesize(ctx context.Context, text string, opts TTSSynthesisOpts) ([]byte, string, error) {
	return nil, "", errTTSDisabled
}
func (o *OpenAITTS) Synthesize(ctx context.Context, text string, opts TTSSynthesisOpts) ([]byte, string, error) {
	return nil, "", errTTSDisabled
}
