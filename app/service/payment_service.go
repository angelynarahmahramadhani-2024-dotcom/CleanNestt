package service

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/helper"
)

type PaymentService struct {
	paymentRepo *repository.PaymentRepository
	orderRepo   *repository.OrderRepository
	outboxRepo  *repository.OutboxRepository
	txManager   *repository.TxManager
	logger      *slog.Logger
}

func NewPaymentService(
	paymentRepo *repository.PaymentRepository,
	orderRepo *repository.OrderRepository,
	outboxRepo *repository.OutboxRepository,
	txManager *repository.TxManager,
	logger *slog.Logger,
) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
		outboxRepo:  outboxRepo,
		txManager:   txManager,
		logger:      logger,
	}
}

func (s *PaymentService) Record(c *fiber.Ctx) error {
	receivedBy, ok := c.Locals("userID").(int64)
	if !ok || receivedBy <= 0 {
		return helper.Unauthorized("sesi kasir tidak valid")
	}

	var req model.RecordPaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var payment *model.Payment

	err := s.txManager.WithTx(ctx, func(tx pgx.Tx) error {
		order, err := s.orderRepo.FindByIDForUpdate(ctx, tx, req.OrderID)
		if err != nil {
			return err
		}
		if order == nil {
			return repository.ErrNotFound
		}
		if order.Status == model.StatusDibatalkan {
			return ErrOrderAlreadyCancelled
		}

		newPaid, newPaymentStatus, err := ComputePaymentUpdate(order.TotalPrice, order.PaidAmount, req.Amount)
		if err != nil {
			return err
		}

		payment = &model.Payment{
			OrderID:    order.ID,
			Amount:     req.Amount,
			Method:     req.Method,
			ReceivedBy: receivedBy,
		}
		if err := s.paymentRepo.CreateWithTx(ctx, tx, payment); err != nil {
			return err
		}

		if err := s.orderRepo.UpdatePaymentWithTx(ctx, tx, order.ID, newPaid, newPaymentStatus); err != nil {
			return err
		}

		if s.outboxRepo != nil {
			return s.outboxRepo.CreateWithTx(ctx, tx, "payment.recorded", map[string]any{
				"payment_id":     payment.ID,
				"order_id":       order.ID,
				"order_code":     order.OrderCode,
				"amount":         payment.Amount,
				"method":         payment.Method,
				"payment_status": newPaymentStatus,
			})
		}
		return nil
	})
	if err != nil {
		return mapOrderError(err)
	}

	updatedOrder, err := s.orderRepo.FindByID(ctx, req.OrderID)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Created(c, "pembayaran berhasil dicatat", map[string]any{
		"payment": payment,
		"order":   updatedOrder,
	}, "")
}

func (s *PaymentService) ListByOrder(c *fiber.Ctx) error {
	orderID, ok := helper.ParamNamedID(c, "orderId")
	if !ok {
		return helper.BadRequest("id pesanan tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	payments, err := s.paymentRepo.ListByOrderID(ctx, orderID)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "riwayat pembayaran pesanan", payments)
}
