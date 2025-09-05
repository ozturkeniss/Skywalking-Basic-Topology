package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"skywalking-basic/internal/orderservice/model"
	"skywalking-basic/internal/orderservice/repository"

	"gorm.io/gorm"
)

type OrderService interface {
	CreateOrder(req *model.CreateOrderRequest) (*model.OrderResponse, error)
	GetOrder(id uint) (*model.OrderResponse, error)
	GetOrders(limit, offset int) ([]*model.OrderResponse, error)
	GetOrdersByUserID(userID uint, limit, offset int) ([]*model.OrderResponse, error)
	UpdateOrderStatus(id uint, status model.OrderStatus) (*model.OrderResponse, error)
	CancelOrder(id uint) error
}

type orderService struct {
	orderRepo         repository.OrderRepository
	userServiceURL    string
	productServiceURL string
}

func NewOrderService(orderRepo repository.OrderRepository, userServiceURL, productServiceURL string) OrderService {
	return &orderService{
		orderRepo:         orderRepo,
		userServiceURL:    userServiceURL,
		productServiceURL: productServiceURL,
	}
}

func (s *orderService) CreateOrder(req *model.CreateOrderRequest) (*model.OrderResponse, error) {
	// Verify user exists
	user, err := s.getUser(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Calculate total price and verify products
	var totalPrice float64
	var orderItems []model.OrderItem

	for _, item := range req.Items {
		product, err := s.getProduct(item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %w", err)
		}
		if product == nil {
			return nil, fmt.Errorf("product with ID %d not found", item.ProductID)
		}

		if product.Stock < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s. Available: %d, Requested: %d", product.Name, product.Stock, item.Quantity)
		}

		itemPrice := product.Price * float64(item.Quantity)
		totalPrice += itemPrice

		orderItems = append(orderItems, model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     itemPrice,
		})
	}

	// Create order
	order := &model.Order{
		UserID:     req.UserID,
		Status:     model.OrderStatusPending,
		TotalPrice: totalPrice,
		OrderItems: orderItems,
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	return s.toOrderResponse(order), nil
}

func (s *orderService) GetOrder(id uint) (*model.OrderResponse, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	return s.toOrderResponse(order), nil
}

func (s *orderService) GetOrders(limit, offset int) ([]*model.OrderResponse, error) {
	orders, err := s.orderRepo.GetAll(limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.OrderResponse
	for _, order := range orders {
		responses = append(responses, s.toOrderResponse(order))
	}

	return responses, nil
}

func (s *orderService) GetOrdersByUserID(userID uint, limit, offset int) ([]*model.OrderResponse, error) {
	orders, err := s.orderRepo.GetByUserID(userID, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.OrderResponse
	for _, order := range orders {
		responses = append(responses, s.toOrderResponse(order))
	}

	return responses, nil
}

func (s *orderService) UpdateOrderStatus(id uint, status model.OrderStatus) (*model.OrderResponse, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	if err := s.orderRepo.UpdateStatus(id, status); err != nil {
		return nil, err
	}

	order.Status = status
	return s.toOrderResponse(order), nil
}

func (s *orderService) CancelOrder(id uint) error {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("order not found")
		}
		return err
	}

	if order.Status == model.OrderStatusDelivered {
		return errors.New("cannot cancel delivered order")
	}

	return s.orderRepo.UpdateStatus(id, model.OrderStatusCancelled)
}

func (s *orderService) getUser(userID uint) (*model.User, error) {
	url := fmt.Sprintf("%s/v1/users/%d", s.userServiceURL, userID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data model.User `json:"data"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

func (s *orderService) getProduct(productID uint) (*model.Product, error) {
	url := fmt.Sprintf("%s/v1/products/%d", s.productServiceURL, productID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data model.Product `json:"data"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

func (s *orderService) toOrderResponse(order *model.Order) *model.OrderResponse {
	var orderItems []model.OrderItemResponse
	for _, item := range order.OrderItems {
		orderItems = append(orderItems, model.OrderItemResponse{
			ID:        item.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		})
	}

	return &model.OrderResponse{
		ID:         order.ID,
		UserID:     order.UserID,
		Status:     order.Status,
		TotalPrice: order.TotalPrice,
		OrderItems: orderItems,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
	}
}
