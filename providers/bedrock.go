// Copyright (C) 2026 Petr Malik
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at <https://mozilla.org/MPL/2.0/>.

package providers

import (
	"context"
	"fmt"
	"maps"

	"github.com/openai/openai-go/v3/option"
	"github.com/petmal/mindtrial/config"
	"github.com/petmal/mindtrial/pkg/logging"
	"github.com/petmal/mindtrial/pkg/utils"
)

// NewBedrock creates a new Amazon Bedrock provider instance with the given configuration.
// It talks to Bedrock's OpenAI-compatible Chat Completions API using a Bedrock API key.
func NewBedrock(cfg config.BedrockClientConfig, availableTools []config.ToolConfig) *Bedrock {
	openAIV3Opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(cfg.GetEndpoint()),
	}
	openaiProvider := newOpenAIV3Provider(availableTools, openAIV3Opts...)

	return &Bedrock{openaiProvider: openaiProvider}
}

// Bedrock implements the Provider interface for models hosted on Amazon Bedrock.
// Bedrock exposes an OpenAI-compatible Chat Completions API, so this provider
// reuses the existing OpenAI v3 implementation.
type Bedrock struct {
	openaiProvider *openAIV3Provider
}

func (b Bedrock) Name() string {
	return config.BEDROCK
}

func (b *Bedrock) Run(ctx context.Context, logger logging.Logger, cfg config.RunConfig, task config.Task) (result Result, err error) {
	openAIV3Params := openAIV3ModelParams{
		ExtraFields: map[string]any{},
	}

	// Default to json-object: many Bedrock-hosted models do not support strict json_schema.
	if !cfg.DisableStructuredOutput {
		openAIV3Params.ResponseFormat = ResponseFormatJSONObject.Ptr()
	}

	if cfg.ModelParams != nil {
		if bedrockParams, ok := cfg.ModelParams.(config.BedrockModelParams); ok {
			b.copyToOpenAIV3Params(bedrockParams, &openAIV3Params)
		} else {
			return result, fmt.Errorf("%w: %s", ErrInvalidModelParams, cfg.Name)
		}
	}

	cfg.ModelParams = openAIV3Params
	return b.openaiProvider.Run(ctx, logger, cfg, task)
}

func (b *Bedrock) Close(ctx context.Context) error {
	return b.openaiProvider.Close(ctx)
}

func (b *Bedrock) copyToOpenAIV3Params(bedrockParams config.BedrockModelParams, openAIV3Params *openAIV3ModelParams) {
	if openAIV3Params.ExtraFields == nil {
		openAIV3Params.ExtraFields = map[string]any{}
	}
	maps.Copy(openAIV3Params.ExtraFields, bedrockParams.Extra)

	if bedrockParams.ResponseFormat != nil {
		switch *bedrockParams.ResponseFormat {
		case config.ModelResponseFormatText:
			openAIV3Params.ResponseFormat = ResponseFormatText.Ptr()
		case config.ModelResponseFormatJSONObject:
			openAIV3Params.ResponseFormat = ResponseFormatJSONObject.Ptr()
		case config.ModelResponseFormatJSONSchema:
			openAIV3Params.ResponseFormat = ResponseFormatJSONSchema.Ptr()
		}
	}

	if bedrockParams.Temperature != nil {
		openAIV3Params.Temperature = utils.Ptr(float64(*bedrockParams.Temperature))
	}
	if bedrockParams.TopP != nil {
		openAIV3Params.TopP = utils.Ptr(float64(*bedrockParams.TopP))
	}
	if bedrockParams.MaxTokens != nil {
		openAIV3Params.MaxTokens = utils.Ptr(int64(*bedrockParams.MaxTokens))
	}
	if bedrockParams.Stream {
		openAIV3Params.Stream = utils.Ptr(true)
	}
}
