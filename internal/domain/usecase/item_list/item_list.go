package item_list

import "mogu_pozvolit/internal/domain/entity"

type ItemListUsecase struct {
	itemRepo
}

func (u *ItemListUsecase) AddItem(i entity.Item) error {

}
