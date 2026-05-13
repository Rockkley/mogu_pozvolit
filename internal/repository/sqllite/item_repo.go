package sqllite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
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
		`INSERT INTO items (id, user_id, title, price, currency, created_at, item_type)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		item.ID.String(),
		item.UserID.String(),
		item.Title,
		item.Price,
		item.Currency,
		item.CreatedAt.UTC().Unix(),
		string(item.Type), // stored as TEXT: "wish" | "expense"
	)

	if err != nil {
		return fmt.Errorf("insert item: %w", err)
	}

	return nil
}

func (r *ItemRepository) ListItemsByUserAndType(
	ctx context.Context,
	userID uuid.UUID,
	typ entity.ItemType,
) ([]entity.Item, error) {
	// No ORDER BY — sorting is the responsibility of the usecase layer,
	// which may need FX-converted prices to sort by cost.
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, title, price, currency, created_at, item_type
		 FROM items
		 WHERE user_id = ? AND item_type = ?`,
		userID.String(), string(typ),
	)

	if err != nil {
		return nil, fmt.Errorf("query items: %w", err)
	}

	defer rows.Close()

	var out []entity.Item

	for rows.Next() {
		var (
			item          entity.Item
			idStr         string
			uidStr        string
			itemTypeStr   string
			createdAtUnix int64
		)

		if err = rows.Scan(
			&idStr, &uidStr,
			&item.Title, &item.Price, &item.Currency,
			&createdAtUnix, &itemTypeStr,
		); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}

		// Use separate variables per parse — avoids reusing the outer err
		// from QueryContext, which makes intent explicit and is safe to refactor.
		itemID, err := uuid.Parse(idStr)

		if err != nil {
			return nil, fmt.Errorf("parse item id %q: %w", idStr, err)
		}

		ownerID, err := uuid.Parse(uidStr)

		if err != nil {
			return nil, fmt.Errorf("parse item user_id %q: %w", uidStr, err)
		}

		item.ID = itemID
		item.UserID = ownerID
		item.Type = entity.ItemType(itemTypeStr)
		item.CreatedAt = time.Unix(createdAtUnix, 0).UTC()
		out = append(out, item)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Return an empty slice, not nil — JSON encodes as [] not null.
	if out == nil {
		out = []entity.Item{}
	}

	return out, nil
}

func (r *ItemRepository) DeleteItem(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM items WHERE id = ? AND user_id = ?`,
		itemID.String(), userID.String(),
	)

	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}

	n, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if n == 0 {
		return apperrors.ErrItemNotFound
	}

	return nil
}
