package relay

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsResponsesEventStreamContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		want        bool
	}{
		{name: "plain", contentType: "text/event-stream", want: true},
		{name: "mixed case with charset", contentType: "Text/Event-Stream; charset=utf-8", want: true},
		{name: "json", contentType: "application/json", want: false},
		{name: "empty", contentType: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isResponsesEventStreamContentType(tt.contentType))
		})
	}
}

func TestOpenAIResponsesRequestFromCompactionRequestPreservesCodexFields(t *testing.T) {
	parallelToolCalls := false
	req := &dto.OpenAIResponsesCompactionRequest{
		Model:              "gpt-5",
		Input:              mustRawMessageForRelayTest(t, "compact this"),
		Instructions:       mustRawMessageForRelayTest(t, "be terse"),
		Tools:              mustRawMessageForRelayTest(t, []map[string]any{{"type": "function", "name": "lookup"}}),
		ParallelToolCalls:  &parallelToolCalls,
		Reasoning:          &dto.Reasoning{Effort: "medium", Summary: "auto"},
		ServiceTier:        "flex",
		PromptCacheKey:     mustRawMessageForRelayTest(t, "pc-123"),
		Text:               mustRawMessageForRelayTest(t, map[string]any{"format": map[string]any{"type": "text"}}),
		PreviousResponseID: "resp-123",
	}

	got := openAIResponsesRequestFromCompactionRequest(req)

	require.NotNil(t, got)
	assert.Equal(t, req.Model, got.Model)
	assert.Equal(t, req.Input, got.Input)
	assert.Equal(t, req.Instructions, got.Instructions)
	assert.Equal(t, req.Tools, got.Tools)
	assert.Equal(t, "false", string(got.ParallelToolCalls))
	assert.Same(t, req.Reasoning, got.Reasoning)
	assert.Equal(t, req.ServiceTier, got.ServiceTier)
	assert.Equal(t, req.PromptCacheKey, got.PromptCacheKey)
	assert.Equal(t, req.Text, got.Text)
	assert.Equal(t, req.PreviousResponseID, got.PreviousResponseID)
}

func mustRawMessageForRelayTest(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := common.Marshal(value)
	require.NoError(t, err)
	return raw
}
