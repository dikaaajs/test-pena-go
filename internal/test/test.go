package service_test

import (
	"order-service/internal/model"
)

// Mock repository
type MockRepo struct{}

func (m *MockRepo) Create(order *model.Order) error {
	order.ID = "mock-id"
	return nil
}

func (m *MockRepo) GetByProductID(productID string) ([]model.Order, error) {
	return []model.Order{
		{ID: "1", ProductID: productID, TotalPrice: 100, Status: "created"},
	}, nil
}

// Mock RabbitMQ
type MockRabbit struct{}

func (m *MockRabbit) Publish(exchange, routingKey string, event interface{}) error {
	return nil
}

// Mock Redis
type MockRedis struct {
	cache map[string]float64
}

func (r *MockRedis) Get(key string) (float64, bool) {
	v, ok := r.cache[key]
	return v, ok
}

func (r *MockRedis) Set(key string, value float64) {
	r.cache[key] = value
}

func (r *MockRedis) GetOrders(productID string) ([]model.Order, bool) {
	return nil, false
}

func (r *MockRedis) SetOrders(productID string, orders []model.Order) {}
