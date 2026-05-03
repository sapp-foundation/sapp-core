package core

import "context"

// Provider defines the interface for Large Language Model adaptors.
type Provider interface {
    // Generate takes a prompt and returns a standardized response.
    Generate(ctx context.Context, prompt string, opts Options) (Response, error)
    // Stream allows for real-time token delivery via a channel.
    Stream(ctx context.Context, prompt string, opts Options) (chan string, error)
}

type Options struct {
    Temperature  float32
    MaxTokens    int
    StopSequences []string
}

type Response struct {
    Content string
    Usage   TokenUsage
}

type TokenUsage struct {
    PromptTokens     int
    CompletionTokens int
}
