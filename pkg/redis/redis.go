package redis

import (
	"encoding/json"
	"time"

	"context"
	"order-service/internal/model"

	"github.com/go-redis/redis/v8"
)

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisClient(addr string) *RedisClient {
	r := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisClient{client: r, ctx: context.Background()}
}

func (r *RedisClient) Get(key string) (float64, bool) {
	val, err := r.client.Get(r.ctx, key).Result()
	if err != nil {
		return 0, false
	}
	var f float64
	json.Unmarshal([]byte(val), &f)
	return f, true
}

func (r *RedisClient) Set(key string, val float64) {
	data, _ := json.Marshal(val)
	r.client.Set(r.ctx, key, data, 5*time.Minute)
}

func (r *RedisClient) GetOrders(productID string) ([]model.Order, bool) {
	key := "orders:" + productID
	val, err := r.client.Get(r.ctx, key).Result()
	if err != nil {
		return nil, false
	}
	var orders []model.Order
	json.Unmarshal([]byte(val), &orders)
	return orders, true
}

func (r *RedisClient) SetOrders(productID string, orders []model.Order) {
	data, _ := json.Marshal(orders)
	r.client.Set(r.ctx, "orders:"+productID, data, 5*time.Minute)
}

// Getter untuk client
func (r *RedisClient) Client() *redis.Client {
	return r.client
}