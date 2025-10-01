package server

import (
	"database/sql"
	"log"
	"net/http"

	"order-service/internal/config"
	"order-service/internal/handler"
	"order-service/internal/repository"
	"order-service/internal/service"
	"order-service/pkg/rabbitmq"
	"order-service/pkg/redis"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

type Server struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Run() {
	// DB
	db, err := sql.Open("mysql", s.cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect DB:", err)
	}

	// Repo
	orderRepo := repository.NewOrderRepository(db)

	// Dependencies
	rabbit := rabbitmq.NewRabbitMQService(s.cfg.RabbitMQURL)
	redisClient := redis.NewRedisClient(s.cfg.RedisURL)

	// Service
	orderSvc := service.NewOrderService(orderRepo, rabbit, redisClient, s.cfg.ProductServiceURL)

	// Handler
	orderHandler := handler.NewOrderHandler(orderSvc)

	// Router
	r := mux.NewRouter()
	r.HandleFunc("/orders", orderHandler.CreateOrder).Methods("POST")
	r.HandleFunc("/orders", orderHandler.GetOrders).Methods("GET")

	log.Fatal(http.ListenAndServe(":"+s.cfg.Port, r))
}
