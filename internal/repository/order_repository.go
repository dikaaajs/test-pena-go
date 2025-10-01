package repository

import (
	"database/sql"
	"time"

	"order-service/internal/model"
)

type OrderRepository struct {
	db *sql.DB
}

type OrderRepositoryInterface interface {
	Create(order *model.Order) error
	GetByProductID(productID string) ([]model.Order, error)
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *model.Order) error {
	query := `INSERT INTO orders (id, product_id, total_price, status, created_at) 
	          VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, order.ID, order.ProductID, order.TotalPrice, order.Status, time.Now())
	return err
}

func (r *OrderRepository) GetByProductID(productID string) ([]model.Order, error) {
	rows, err := r.db.Query(`SELECT id, product_id, total_price, status, created_at 
	                         FROM orders WHERE product_id = ?`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.ProductID, &o.TotalPrice, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}
