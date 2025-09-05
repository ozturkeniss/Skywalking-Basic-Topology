package repository

import (
	"skywalking-basic/internal/orderservice/model"

	"gorm.io/gorm"
)

type OrderRepository interface {
	Create(order *model.Order) error
	GetByID(id uint) (*model.Order, error)
	GetByUserID(userID uint, limit, offset int) ([]*model.Order, error)
	GetAll(limit, offset int) ([]*model.Order, error)
	UpdateStatus(id uint, status model.OrderStatus) error
	Delete(id uint) error
	Count() (int64, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) GetByID(id uint) (*model.Order, error) {
	var order model.Order
	err := r.db.Preload("OrderItems").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) GetByUserID(userID uint, limit, offset int) ([]*model.Order, error) {
	var orders []*model.Order
	query := r.db.Model(&model.Order{}).Preload("OrderItems").Where("user_id = ?", userID)
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	if offset > 0 {
		query = query.Offset(offset)
	}
	
	err := query.Find(&orders).Error
	return orders, err
}

func (r *orderRepository) GetAll(limit, offset int) ([]*model.Order, error) {
	var orders []*model.Order
	query := r.db.Model(&model.Order{}).Preload("OrderItems")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	if offset > 0 {
		query = query.Offset(offset)
	}
	
	err := query.Find(&orders).Error
	return orders, err
}

func (r *orderRepository) UpdateStatus(id uint, status model.OrderStatus) error {
	return r.db.Model(&model.Order{}).Where("id = ?", id).Update("status", status).Error
}

func (r *orderRepository) Delete(id uint) error {
	return r.db.Delete(&model.Order{}, id).Error
}

func (r *orderRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Order{}).Count(&count).Error
	return count, err
}
