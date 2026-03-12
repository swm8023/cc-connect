package core

import (
	"context"
	"errors"
)

var errSpeechDisabled = errors.New("speech module has been removed")

type SpeechToText interface {
	Transcribe(ctx context.Context, audio []byte, format, language string) (string, error)
}

type SpeechCfg struct {
	Enabled  bool
	Language string
	STT      SpeechToText
}

type OpenAIWhisper struct{}
type QwenASR struct{}

func NewOpenAIWhisper(apiKey, baseURL, model string) *OpenAIWhisper { return nil }
func NewQwenASR(apiKey, baseURL, model string) *QwenASR             { return nil }

func (o *OpenAIWhisper) Transcribe(ctx context.Context, audio []byte, format, language string) (string, error) {
	return "", errSpeechDisabled
}
func (q *QwenASR) Transcribe(ctx context.Context, audio []byte, format, language string) (string, error) {
	return "", errSpeechDisabled
}

func TranscribeAudio(ctx context.Context, stt SpeechToText, audio *AudioAttachment, lang string) (string, error) {
	return "", errSpeechDisabled
}

func ConvertAudioToOpus(ctx context.Context, data []byte, fromFormat string) ([]byte, error) {
	return nil, errSpeechDisabled
}
