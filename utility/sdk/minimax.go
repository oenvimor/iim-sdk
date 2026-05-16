package sdk

import (
	"context"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/iimeta/iim-sdk/internal/config"
	"github.com/iimeta/iim-sdk/internal/errors"
	"github.com/iimeta/iim-sdk/utility/logger"
	"github.com/iimeta/iim-sdk/utility/util"
	"time"
)

var minimaxRoundRobin = new(util.RoundRobin)

func getMinimaxApiKey(ctx context.Context, model string) string {
	apiKey := minimaxRoundRobin.PickKey(config.Cfg.Sdk.Minimax.Models[model].ApiKeys)
	logger.Infof(ctx, "getMinimaxApiKey model: %s, apiKey: %s", model, apiKey)
	return apiKey
}

type MinimaxChatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type MinimaxChatCompletionReq struct {
	Model     string                         `json:"model"`
	MaxTokens int                            `json:"max_tokens"`
	Messages  []MinimaxChatCompletionMessage `json:"messages"`
}

type MinimaxChatCompletionRes struct {
	Id      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func MiniMaxChatCompletion(ctx context.Context, model string, messages []MinimaxChatCompletionMessage, retry ...int) (res *MinimaxChatCompletionRes, err error) {

	if len(retry) > 5 {
		return nil, errors.New("响应超时, 请重试...")
	}

	logger.Infof(ctx, "MiniMaxChatCompletion model: %s", model)

	now := gtime.Now().UnixMilli()
	apiKey := getMinimaxApiKey(ctx, model)

	defer func() {
		logger.Infof(ctx, "MiniMaxChatCompletion model: %s, apiKey: %s, totalTime: %d ms", model, apiKey, gtime.Now().UnixMilli()-now)
	}()

	maxTokens := 4096
	if config.Cfg.Sdk.Minimax.Models[model].MaxTokens > 0 {
		maxTokens = config.Cfg.Sdk.Minimax.Models[model].MaxTokens
	}

	minimaxChatCompletionReq := MinimaxChatCompletionReq{
		Model:     model,
		MaxTokens: maxTokens,
		Messages:  messages,
	}

	header := make(map[string]string)
	header["x-api-key"] = apiKey
	header["anthropic-version"] = "2023-06-01"

	minimaxChatCompletionRes := new(MinimaxChatCompletionRes)
	err = util.HttpPostJson(ctx,
		config.Cfg.Sdk.Minimax.Models[model].BaseUrl+config.Cfg.Sdk.Minimax.Models[model].Path,
		header,
		minimaxChatCompletionReq,
		&minimaxChatCompletionRes,
		config.Cfg.Sdk.Minimax.Models[model].ProxyUrl,
	)
	if err != nil {
		logger.Error(ctx, err)
		return MiniMaxChatCompletion(ctx, model, messages, append(retry, 1)...)
	}

	if minimaxChatCompletionRes.Error.Type != "" {
		logger.Error(ctx, gjson.MustEncodeString(minimaxChatCompletionRes))
		if len(retry) < 5 {
			time.Sleep(3 * time.Second)
			return MiniMaxChatCompletion(ctx, model, messages, append(retry, 1)...)
		}
		return minimaxChatCompletionRes, gerror.Newf("MiniMax Error Type: %s, Message: %s, 发生错误, 请联系作者处理...", minimaxChatCompletionRes.Error.Type, minimaxChatCompletionRes.Error.Message)
	}

	return minimaxChatCompletionRes, nil
}
