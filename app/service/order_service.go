package service

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/helper"
)

type OrderService struct {
	orderRepo    *repository.OrderRepository
	serviceRepo  *repository.ServiceRepository
	customerRepo *repository.CustomerRepository
	outboxRepo   *repository.OutboxRepository
	txManager    *repository.TxManager
	logger       *slog.Logger
}

func NewOrderService(
	orderRepo *repository.OrderRepository,
	serviceRepo *repository.ServiceRepository,
	customerRepo *repository.CustomerRepository,
	outboxRepo *repository.OutboxRepository,
	txManager *repository.TxManager,
	logger *slog.Logger,
) *OrderService {
	return &OrderService{
		orderRepo:    orderRepo,
		serviceRepo:  serviceRepo,
		customerRepo: customerRepo,
		outboxRepo:   outboxRepo,
		txManager:    txManager,
		logger:       logger,
	}
}

func (s *OrderService) Create(c *fiber.Ctx) error {
	cashierID, ok := c.Locals("userID").(int64)
	if !ok || cashierID <= 0 {
		return helper.Unauthorized("sesi kasir tidak valid")
	}

	var req model.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	cust, err := s.customerRepo.FindByID(ctx, req.CustomerID)
	if err != nil {
		return helper.Internal(err)
	}
	if cust == nil {
		return helper.NotFound("pelanggan tidak ditemukan")
	}

	var totalPrice float64
	maxEstimatedDays := 1
	orderItems := make([]model.OrderItem, 0, len(req.Items))

	for _, itemInput := range req.Items {
		srv, err := s.serviceRepo.FindByID(ctx, itemInput.ServiceID)
		if err != nil {
			return helper.Internal(err)
		}
		if srv == nil {
			return helper.NotFound(fmt.Sprintf("layanan id %d tidak ditemukan", itemInput.ServiceID))
		}
		if !srv.IsActive {
			return helper.Unprocessable(ErrServiceInactive.Error())
		}

		subtotal := CalculateSubtotal(itemInput.Quantity, *srv)
		totalPrice += subtotal
		if srv.EstimatedDays > maxEstimatedDays {
			maxEstimatedDays = srv.EstimatedDays
		}

		orderItems = append(orderItems, model.OrderItem{
			ServiceID:    srv.ID,
			ServiceName:  srv.Name,
			Quantity:     itemInput.Quantity,
			Unit:         srv.Unit,
			PricePerUnit: srv.PricePerUnit,
			Subtotal:     subtotal,
		})
	}

	order := &model.Order{
		OrderCode:       helper.GenerateOrderCode(),
		CustomerID:      cust.ID,
		CustomerName:    cust.Name,
		CashierID:       cashierID,
		Status:          model.StatusDiterima,
		TotalPrice:      totalPrice,
		PaidAmount:      0,
		PaymentStatus:   model.PaymentBelum,
		Notes:           strings.TrimSpace(req.Notes),
		EstimatedDoneAt: time.Now().AddDate(0, 0, maxEstimatedDays),
		Items:           orderItems,
	}

	err = s.txManager.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.orderRepo.CreateWithTx(ctx, tx, order); err != nil {
			return err
		}
		if s.outboxRepo != nil {
			return s.outboxRepo.CreateWithTx(ctx, tx, "order.created", map[string]any{
				"order_id":    order.ID,
				"order_code":  order.OrderCode,
				"customer_id": order.CustomerID,
				"total_price": order.TotalPrice,
				"status":      order.Status,
			})
		}
		return nil
	})
	if err != nil {
		s.logger.Error("create order failed", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	return helper.Created(c, "pesanan laundry berhasil dibuat", order, "")
}

func (s *OrderService) List(c *fiber.Ctx) error {
	q := helper.ParseListQuery(c)
	offset := (q.Page - 1) * q.Limit

	var filter model.OrderFilter
	filter.Limit = q.Limit
	filter.Offset = offset

	if st := strings.TrimSpace(c.Query("status")); st != "" {
		filter.Status = &st
	}
	if custStr := strings.TrimSpace(c.Query("customer_id")); custStr != "" {
		if cid, err := strconv.ParseInt(custStr, 10, 64); err == nil && cid > 0 {
			filter.CustomerID = &cid
		}
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	orders, total, err := s.orderRepo.List(ctx, filter)
	if err != nil {
		return helper.Internal(err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(q.Limit)))
	return helper.SuccessList(c, "daftar pesanan", orders, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

func (s *OrderService) Get(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id pesanan tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	order, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	if order == nil {
		return helper.NotFound("pesanan tidak ditemukan")
	}

	role, _ := c.Locals("userRole").(string)
	if role == model.RoleCustomer {
		userID, _ := c.Locals("userID").(int64)
		cust, err := s.customerRepo.FindByUserID(ctx, userID)
		if err != nil || cust == nil || cust.ID != order.CustomerID {
			return helper.NotFound("pesanan tidak ditemukan")
		}
	}

	return helper.Success(c, fiber.StatusOK, "detail pesanan", order)
}

func (s *OrderService) TrackByCode(c *fiber.Ctx) error {
	code := strings.TrimSpace(c.Query("code"))
	if code == "" {
		return helper.BadRequest("parameter code wajib diisi (contoh: ?code=CN-...)")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	order, err := s.orderRepo.FindByCode(ctx, code)
	if err != nil {
		return helper.Internal(err)
	}
	if order == nil {
		return helper.NotFound("pesanan dengan kode tersebut tidak ditemukan")
	}

	return helper.Success(c, fiber.StatusOK, "informasi pelacakan pesanan", map[string]any{
		"order_code":        order.OrderCode,
		"customer_name":     order.CustomerName,
		"status":            order.Status,
		"total_price":       order.TotalPrice,
		"paid_amount":       order.PaidAmount,
		"payment_status":    order.PaymentStatus,
		"estimated_done_at": order.EstimatedDoneAt,
		"items":             order.Items,
		"status_logs":       order.Logs,
	})
}

func (s *OrderService) ListMine(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int64)
	if !ok || userID <= 0 {
		return helper.Unauthorized("sesi login tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	cust, err := s.customerRepo.FindByUserID(ctx, userID)
	if err != nil {
		return helper.Internal(err)
	}
	if cust == nil {
		return helper.NotFound("data profil pelanggan tidak ditemukan")
	}

	orders, _, err := s.orderRepo.List(ctx, model.OrderFilter{
		CustomerID: &cust.ID,
		Limit:      50,
	})
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "riwayat pesanan pelanggan", orders)
}

func (s *OrderService) UpdateStatus(c *fiber.Ctx) error {
	changedBy, ok := c.Locals("userID").(int64)
	if !ok || changedBy <= 0 {
		return helper.Unauthorized("sesi login tidak valid")
	}

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id pesanan tidak valid")
	}

	var req model.UpdateOrderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	err := s.txManager.WithTx(ctx, func(tx pgx.Tx) error {
		order, err := s.orderRepo.FindByIDForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if order == nil {
			return repository.ErrNotFound
		}

		if err := ValidateStatusTransition(order.Status, req.NewStatus, order.PaymentStatus); err != nil {
			return err
		}

		if err := s.orderRepo.UpdateStatusWithTx(ctx, tx, order.ID, req.NewStatus); err != nil {
			return err
		}

		note := strings.TrimSpace(req.Note)
		if note == "" {
			note = fmt.Sprintf("Status diubah dari %s ke %s", order.Status, req.NewStatus)
		}
		if err := s.orderRepo.CreateStatusLogWithTx(ctx, tx, &model.OrderStatusLog{
			OrderID:   order.ID,
			OldStatus: order.Status,
			NewStatus: req.NewStatus,
			ChangedBy: changedBy,
			Note:      note,
		}); err != nil {
			return err
		}

		if s.outboxRepo != nil {
			return s.outboxRepo.CreateWithTx(ctx, tx, "order.status_updated", map[string]any{
				"order_id":   order.ID,
				"order_code": order.OrderCode,
				"old_status": order.Status,
				"new_status": req.NewStatus,
			})
		}
		return nil
	})
	if err != nil {
		return mapOrderError(err)
	}

	updated, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "status pesanan berhasil diperbarui", updated)
}

func (s *OrderService) Cancel(c *fiber.Ctx) error {
	cancelledBy, ok := c.Locals("userID").(int64)
	if !ok || cancelledBy <= 0 {
		return helper.Unauthorized("sesi login tidak valid")
	}

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id pesanan tidak valid")
	}

	var req model.CancelOrderRequest
	_ = c.BodyParser(&req)

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	err := s.txManager.WithTx(ctx, func(tx pgx.Tx) error {
		order, err := s.orderRepo.FindByIDForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if order == nil {
			return repository.ErrNotFound
		}

		if err := ValidateCancelStatus(order.Status); err != nil {
			return err
		}

		if err := s.orderRepo.UpdateStatusWithTx(ctx, tx, order.ID, model.StatusDibatalkan); err != nil {
			return err
		}

		note := "Pesanan dibatalkan"
		if reason := strings.TrimSpace(req.Reason); reason != "" {
			note = "Pesanan dibatalkan. Alasan: " + reason
		}

		if err := s.orderRepo.CreateStatusLogWithTx(ctx, tx, &model.OrderStatusLog{
			OrderID:   order.ID,
			OldStatus: order.Status,
			NewStatus: model.StatusDibatalkan,
			ChangedBy: cancelledBy,
			Note:      note,
		}); err != nil {
			return err
		}

		if s.outboxRepo != nil {
			return s.outboxRepo.CreateWithTx(ctx, tx, "order.cancelled", map[string]any{
				"order_id":   order.ID,
				"order_code": order.OrderCode,
				"reason":     req.Reason,
			})
		}
		return nil
	})
	if err != nil {
		return mapOrderError(err)
	}

	updated, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "pesanan berhasil dibatalkan", updated)
}

func mapOrderError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("pesanan tidak ditemukan")
	case errors.Is(err, ErrInvalidStatusTransition),
		errors.Is(err, ErrOrderNotFullyPaid),
		errors.Is(err, ErrOrderAlreadyCancelled),
		errors.Is(err, ErrServiceInactive),
		errors.Is(err, ErrPaymentExceedsTotal):
		return helper.Unprocessable(err.Error())
	default:
		return helper.Internal(err)
	}
}
