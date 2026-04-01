package entity

type ItemType int

const (
	RegularItem ItemType = iota
	OnceItem
)

type Item struct {
	Title string
	Price int64
	Type  ItemType
}
