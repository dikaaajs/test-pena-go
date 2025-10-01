package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"order-service/internal/model"
	"order-service/internal/repository"
	"order-service/pkg/rabbitmq"
	"order-service/pkg/redis"

	"github.com/google/uuid"
)

type OrderService struct {
	repo        repository.OrderRepositoryInterface
	rabbit      *rabbitmq.RabbitMQService
	redisClient *redis.RedisClient
	productSvc  string
}

func NewOrderService(repo repository.OrderRepositoryInterface, rabbit *rabbitmq.RabbitMQService, r *redis.RedisClient, productSvc string) *OrderService {
	return &OrderService{
		repo:        repo,
		rabbit:      rabbit,
		redisClient: r,
		productSvc:  productSvc,
	}
}

// check product
func (s *OrderService) checkProduct(productID string) (float64, error) {
	println("checking product")
	println(s.productSvc)

	// cek cache dulu
	cacheKey := "product:" + productID
	if price, ok := s.redisClient.Get(cacheKey); ok {
		return price, nil
	}

	// get ke product-service
	resp, err := http.Get(fmt.Sprintf("%s/products/%s", s.productSvc, productID))
	if err != nil {
		println("gagal get product")
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("product not found")
	}

	body, _ := io.ReadAll(resp.Body)
	var data struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Price string `json:"price"`
	}
	json.Unmarshal(body, &data)
	price, _ := strconv.ParseFloat(data.Price, 64)

	// simpan cache
	s.redisClient.Set(cacheKey, price)
	return price, nil
}

// buat order
func (s *OrderService) CreateOrder(productID string, qty float64) (*model.Order, error) {
	price, err := s.checkProduct(productID)
	if err != nil {
		return nil, err
	}

	order := &model.Order{
		ID:         uuid.New().String(),
		ProductID:  productID,
		TotalPrice: price * qty,
		Status:     "created",
	}

	// save db
	if err := s.repo.Create(order); err != nil {
		return nil, err
	}

	// publish event
	event := map[string]interface{}{
		"orderId":    order.ID,
		"productId":  order.ProductID,
		"quantity":   qty,
		"totalPrice": order.TotalPrice,
	}
	s.rabbit.Publish("order", "order.created", event)

	return order, nil
}

// ambil order by productId
func (s *OrderService) GetOrdersByProductID(productID string) ([]model.Order, error) {
	// cek cache
	if orders, ok := s.redisClient.GetOrders(productID); ok {
		return orders, nil
	}

	orders, err := s.repo.GetByProductID(productID)
	if err != nil {
		return nil, err
	}

	s.redisClient.SetOrders(productID, orders)
	return orders, nil
}
