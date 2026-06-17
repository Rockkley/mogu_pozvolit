package sqlite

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
	var periodDays *int
	if item.PeriodDays > 0 {
		periodDays = &item.PeriodDays
	}

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO items
		   (id, user_id, title, price, currency, created_at, item_type,
		    expense_kind, category, period_code, period_days, source)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID.String(),
		item.UserID.String(),
		item.Title,
		item.Price,
		item.Currency,
		item.CreatedAt.UTC().Unix(),
		string(item.Type),
		string(item.ExpenseKind),
		string(item.Category),
		string(item.Period),
		periodDays,
		string(item.Source),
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
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, title, price, currency, created_at, item_type,
		        expense_kind, category, period_code, period_days, source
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
			item           entity.Item
			idStr          string
			uidStr         string
			itemTypeStr    string
			createdAtUnix  int64
			expenseKindStr string
			categoryStr    string
			periodStr      string
			periodDaysNull sql.NullInt64
			sourceStr      string
		)

		if err = rows.Scan(
			&idStr, &uidStr,
			&item.Title, &item.Price, &item.Currency,
			&createdAtUnix, &itemTypeStr,
			&expenseKindStr, &categoryStr, &periodStr, &periodDaysNull,
			&sourceStr,
		); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}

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
		item.ExpenseKind = entity.ExpenseKind(expenseKindStr)
		item.Category = entity.ExpenseCategory(categoryStr)
		item.Period = entity.RecurringPeriod(periodStr)
		item.Source = entity.ItemSource(sourceStr)
		if periodDaysNull.Valid {
			item.PeriodDays = int(periodDaysNull.Int64)
		}

		out = append(out, item)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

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
