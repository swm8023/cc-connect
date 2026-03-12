package core

import "context"

// AudioSender is an optional interface for platforms that support sending audio.
type AudioSender interface {
	SendAudio(ctx context.Context, replyCtx any, audio []byte, filename string) error
}
