package sqllite

import (
	"context"
	"mogu_pozvolit/internal/domain/entity"
)

type ItemRepository struct {
}

func (r ItemRepository) AddItem(ctx context.Context, item entity.Item) error {
	//TODO implement me
	panic("implement me")
}

func (r ItemRepository) DeleteItem(ctx context.Context, item entity.Item) error {
	//TODO implement me
	panic("implement me")
}
