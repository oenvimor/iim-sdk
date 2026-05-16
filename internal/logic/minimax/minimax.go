package minimax

import (
	"context"
	"encoding/json"
	"github.com/iimeta/iim-sdk/internal/model"
	"github.com/iimeta/iim-sdk/internal/service"
	"github.com/iimeta/iim-sdk/utility/logger"
	"github.com/iimeta/iim-sdk/utility/sdk"
)

type sMinimax struct{}

func init() {
	service.RegisterMinimax(New())
}

func New() service.IMinimax {
	return &sMinimax{}
}

func (s *sMinimax) Text(ctx context.Context, robot *model.Robot, message *model.Message) (*model.Text, error) {

	messages := make([]sdk.MinimaxChatCompletionMessage, 0)

	if message.IsWithContext {
		contexts := service.Common().GetMessageContext(ctx, robot, message)
		for _, context := range contexts {
			minimaxMessage := sdk.MinimaxChatCompletionMessage{}
			if err := json.Unmarshal([]byte(context), &minimaxMessage); err != nil {
				logger.Error(ctx, err)
				continue
			}
			messages = append(messages, minimaxMessage)
		}
	}

	messages = append(messages, sdk.MinimaxChatCompletionMessage{
		Role:    sdk.RoleUser,
		Content: message.Prompt,
	})

	response, err := sdk.MiniMaxChatCompletion(ctx, robot.Model, messages)
	if err != nil {
		logger.Error(ctx, err)
		return nil, err
	}

	content := ""
	for _, item := range response.Content {
		if item.Type == "text" {
			content = item.Text
			break
		}
	}

	assistantMsg := sdk.MinimaxChatCompletionMessage{
		Role:    sdk.RoleAssistant,
		Content: content,
	}
	err = service.Common().SaveMessageContext(ctx, robot, message, assistantMsg)
	if err != nil {
		logger.Error(ctx, err)
		return nil, err
	}

	return &model.Text{
		Content: content,
		Usage: &model.Usage{
			PromptTokens:     response.Usage.InputTokens,
			CompletionTokens: response.Usage.OutputTokens,
			TotalTokens:      response.Usage.InputTokens + response.Usage.OutputTokens,
		},
	}, nil
}
