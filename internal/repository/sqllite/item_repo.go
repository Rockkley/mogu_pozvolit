package sqllite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
)

type ItemRepository struct {
	db *sql.DB
}

func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

func (r *ItemRepository) AddItem(ctx context.Context, item entity.Item) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO items (id, user_id, title, price, currency, created_at, item_type) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		item.ID.String(), item.UserID.String(), item.Title, item.Price, item.Currency, item.CreatedAt.Unix(), int(item.Type),
	)
	if err != nil {
		return fmt.Errorf("insert item: %w", err)
	}
	return nil
}

func (r *ItemRepository) ListItemsByUserAndType(ctx context.Context, userID uuid.UUID, typ entity.ItemType) ([]entity.Item, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, title, price, currency, created_at, item_type FROM items WHERE user_id = ? AND item_type = ? ORDER BY title`,
		userID.String(), int(typ),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []entity.Item
	for rows.Next() {
		var it entity.Item
		var idStr, uidStr string
		var itype int
		var createdAtUnix int64
		if err := rows.Scan(&idStr, &uidStr, &it.Title, &it.Price, &it.Currency, &createdAtUnix, &itype); err != nil {
			return nil, err
		}
		it.ID, err = uuid.Parse(idStr)
		if err != nil {
			return nil, err
		}
		it.UserID, err = uuid.Parse(uidStr)
		if err != nil {
			return nil, err
		}
		it.Type = entity.ItemType(itype)
		it.CreatedAt = time.Unix(createdAtUnix, 0)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *ItemRepository) DeleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM items WHERE id = ? AND user_id = ?`,
		itemID.String(), userID.String(),
	)

	if err != nil {
		return err
	}
	n, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}
