// Copyright (C) 2026 Petr Malik
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at <https://mozilla.org/MPL/2.0/>.

package providers

import (
	"context"
	"testing"

	"github.com/petmal/mindtrial/config"
	"github.com/petmal/mindtrial/pkg/testutils"
	"github.com/stretchr/testify/require"
)

func TestBedrock_Run_IncompatibleResponseFormat(t *testing.T) {
	logger := testutils.NewTestLogger(t)
	p := &Bedrock{} // nil client is sufficient to exercise parameter mapping and validation

	runCfg := config.RunConfig{
		Name:                    "test-run",
		Model:                   "us.anthropic.claude-sonnet-4-6",
		DisableStructuredOutput: true,
		ModelParams: config.BedrockModelParams{
			ResponseFormat: testutils.Ptr(config.ModelResponseFormatJSONObject),
		},
	}
	task := config.Task{Name: "t"}
	_, err := p.Run(context.Background(), logger, runCfg, task)
	require.ErrorIs(t, err, ErrIncompatibleResponseFormat)
}

func TestBedrock_FileTypeNotSupported(t *testing.T) {
	logger := testutils.NewTestLogger(t)
	p := &Bedrock{} // nil client is sufficient to exercise early validation

	runCfg := config.RunConfig{Name: "test-run", Model: "us.anthropic.claude-sonnet-4-6"}
	task := config.Task{
		Name:  "bad_file_type",
		Files: []config.TaskFile{mockTaskFile(t, "file.txt", "file://file.txt", "text/plain")},
	}
	_, err := p.Run(context.Background(), logger, runCfg, task)
	require.ErrorIs(t, err, ErrFileNotSupported)
}

func TestBedrockCopyToOpenAIV3Params(t *testing.T) {
	buildParams := func(t *testing.T, cfg config.RunConfig) openAIV3ModelParams {
		params := openAIV3ModelParams{
			ResponseFormat: ResponseFormatJSONObject.Ptr(),
			ExtraFields:    map[string]any{},
		}
		if cfg.ModelParams == nil {
			return params
		}
		bedrockParams, ok := cfg.ModelParams.(config.BedrockModelParams)
		require.True(t, ok)

		provider := &Bedrock{}
		provider.copyToOpenAIV3Params(bedrockParams, &params)
		return params
	}

	t.Run("user extra fields are copied to ExtraFields", func(t *testing.T) {
		cfg := config.RunConfig{
			Name: "run",
			ModelParams: config.BedrockModelParams{
				Extra: map[string]any{
					"amazon-bedrock-guardrailConfig": map[string]any{
						"tagSuffix": "xyz",
					},
				},
			},
		}
		params := buildParams(t, cfg)
		guardrail, ok := params.ExtraFields["amazon-bedrock-guardrailConfig"].(map[string]any)
		require.True(t, ok)
		require.Equal(t, "xyz", guardrail["tagSuffix"])
	})

	t.Run("numeric parameters with type conversion", func(t *testing.T) {
		temp := float32(0.7)
		topP := float32(0.9)
		maxTokens := int32(1000)

		cfg := config.RunConfig{
			Name: "run",
			ModelParams: config.BedrockModelParams{
				Temperature: &temp,
				TopP:        &topP,
				MaxTokens:   &maxTokens,
			},
		}

		params := buildParams(t, cfg)
		require.IsType(t, (*float64)(nil), params.Temperature)
		require.IsType(t, (*float64)(nil), params.TopP)
		require.InDelta(t, 0.7, *params.Temperature, 0.0001)
		require.InDelta(t, 0.9, *params.TopP, 0.0001)
		require.IsType(t, (*int64)(nil), params.MaxTokens)
		require.Equal(t, int64(1000), *params.MaxTokens)
	})

	t.Run("ResponseFormat mapping", func(t *testing.T) {
		tests := []struct {
			name   string
			format config.ModelResponseFormat
			want   ResponseFormat
		}{
			{"Text", config.ModelResponseFormatText, ResponseFormatText},
			{"JSONObject", config.ModelResponseFormatJSONObject, ResponseFormatJSONObject},
			{"JSONSchema", config.ModelResponseFormatJSONSchema, ResponseFormatJSONSchema},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cfg := config.RunConfig{
					Name: "run",
					ModelParams: config.BedrockModelParams{
						ResponseFormat: &tt.format,
					},
				}

				params := buildParams(t, cfg)
				require.NotNil(t, params.ResponseFormat)
				require.Equal(t, tt.want, *params.ResponseFormat)
			})
		}
	})

	t.Run("Stream enables streaming mode", func(t *testing.T) {
		cfg := config.RunConfig{
			Name: "run",
			ModelParams: config.BedrockModelParams{
				Stream: true,
			},
		}
		params := buildParams(t, cfg)
		require.NotNil(t, params.Stream)
		require.True(t, *params.Stream)
	})

	t.Run("nil parameters remain at defaults", func(t *testing.T) {
		cfg := config.RunConfig{
			Name:        "run",
			ModelParams: config.BedrockModelParams{},
		}

		params := buildParams(t, cfg)
		require.Nil(t, params.Temperature)
		require.Nil(t, params.TopP)
		require.Nil(t, params.MaxTokens)
		require.Nil(t, params.Stream)
		require.NotNil(t, params.ResponseFormat)
		require.Equal(t, ResponseFormatJSONObject, *params.ResponseFormat)
	})
}
