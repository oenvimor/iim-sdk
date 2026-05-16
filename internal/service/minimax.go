package service

import (
	"context"

	"github.com/iimeta/iim-sdk/internal/model"
)

type (
	IMinimax interface {
		Text(ctx context.Context, robot *model.Robot, message *model.Message) (*model.Text, error)
	}
)

var (
	localMinimax IMinimax
)

func Minimax() IMinimax {
	if localMinimax == nil {
		panic("implement not found for interface IMinimax, forgot register?")
	}
	return localMinimax
}

func RegisterMinimax(i IMinimax) {
	localMinimax = i
}
