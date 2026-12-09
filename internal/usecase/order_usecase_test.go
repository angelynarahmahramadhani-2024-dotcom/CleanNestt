package usecase_test

import (
	"context"
	"errors"
	"testing"

	"cleannest/internal/domain"
	"cleannest/internal/repository"
	"cleannest/internal/usecase"
)

func setupOrderDeps() (usecase.OrderUsecase, usecase.PaymentUsecase) {
	store := repository.NewMemoryStore()
	orderRepo := repository.NewMemoryOrderRepository(store)
	serviceRepo := repository.NewMemoryServiceRepository(store)
	customerRepo := repository.NewMemoryCustomerRepository(store)
	paymentRepo := repository.NewMemoryPaymentRepository(store)

	return usecase.NewOrderUsecase(orderRepo, serviceRepo, customerRepo),
		usecase.NewPaymentUsecase(paymentRepo, orderRepo)
}

func TestCreateOrderAppliesMinQtyAndSnapshot(t *testing.T) {
	orderUC, _ := setupOrderDeps()
	ctx := context.Background()

	// Service 1: Cuci Setrika Reguler (7000/kg, min 3 kg) -> 2 kg ditagih 3 kg = 21000
	// Service 7: Cuci Karpet (15000/m2, min 0) -> 4.5 m2 = 67500
	order, err := orderUC.CreateOrder(ctx, 2, usecase.CreateOrderRequest{
		CustomerID: 1,
		Notes:      "Pisahkan baju putih",
		Items: []usecase.OrderItemInput{
			{ServiceID: 1, Quantity: 2},
			{ServiceID: 7, Quantity: 4.5},
		},
	})
	if err != nil {
		t.Fatalf("gagal membuat order: %v", err)
	}
	if order.TotalPrice != 88500 {
		t.Fatalf("total harga harus 88500, dapat %.2f", order.TotalPrice)
	}
	if order.Status != domain.StatusDiterima {
		t.Fatalf("status awal harus diterima, dapat %s", order.Status)
	}
	if order.PaymentStatus != domain.PaymentBelum {
		t.Fatalf("status pembayaran awal harus belum, dapat %s", order.PaymentStatus)
	}
}

func TestOrderStatusAndPaymentRules(t *testing.T) {
	orderUC, paymentUC := setupOrderDeps()
	ctx := context.Background()

	order, err := orderUC.CreateOrder(ctx, 2, usecase.CreateOrderRequest{
		CustomerID: 1,
		Items:      []usecase.OrderItemInput{{ServiceID: 4, Quantity: 1}}, // Bed Cover 25000
	})
	if err != nil {
		t.Fatalf("gagal buat order: %v", err)
	}

	// Tidak boleh lompat status
	if _, err := orderUC.UpdateOrderStatus(ctx, order.ID, 2, usecase.UpdateOrderStatusRequest{
		NewStatus: domain.StatusSiapDiambil,
	}); !errors.Is(err, domain.ErrInvalidStatusTransition) {
		t.Fatalf("expected ErrInvalidStatusTransition, got %v", err)
	}

	// Transisi valid: diterima -> diproses -> siap_diambil
	if _, err := orderUC.UpdateOrderStatus(ctx, order.ID, 2, usecase.UpdateOrderStatusRequest{
		NewStatus: domain.StatusDiproses,
	}); err != nil {
		t.Fatalf("gagal ke diproses: %v", err)
	}
	if _, err := orderUC.UpdateOrderStatus(ctx, order.ID, 2, usecase.UpdateOrderStatusRequest{
		NewStatus: domain.StatusSiapDiambil,
	}); err != nil {
		t.Fatalf("gagal ke siap_diambil: %v", err)
	}

	// Tidak boleh selesai sebelum lunas
	if _, err := orderUC.UpdateOrderStatus(ctx, order.ID, 2, usecase.UpdateOrderStatusRequest{
		NewStatus: domain.StatusSelesai,
	}); !errors.Is(err, domain.ErrOrderNotFullyPaid) {
		t.Fatalf("expected ErrOrderNotFullyPaid, got %v", err)
	}

	// Tidak boleh bayar melebihi total tagihan
	if _, _, err := paymentUC.RecordPayment(ctx, 2, usecase.RecordPaymentRequest{
		OrderID: order.ID,
		Amount:  30000,
		Method:  domain.MethodCash,
	}); !errors.Is(err, domain.ErrPaymentExceedsTotal) {
		t.Fatalf("expected ErrPaymentExceedsTotal, got %v", err)
	}

	// Bayar DP 10000 -> status sebagian
	_, updated, err := paymentUC.RecordPayment(ctx, 2, usecase.RecordPaymentRequest{
		OrderID: order.ID,
		Amount:  10000,
		Method:  domain.MethodQRIS,
	})
	if err != nil {
		t.Fatalf("gagal bayar DP: %v", err)
	}
	if updated.PaymentStatus != domain.PaymentSebagian {
		t.Fatalf("status bayar harus sebagian, dapat %s", updated.PaymentStatus)
	}

	// Pelunasan 15000 -> lunas -> bisa selesai
	_, updated, err = paymentUC.RecordPayment(ctx, 2, usecase.RecordPaymentRequest{
		OrderID: order.ID,
		Amount:  15000,
		Method:  domain.MethodTransfer,
	})
	if err != nil || updated.PaymentStatus != domain.PaymentLunas {
		t.Fatalf("gagal pelunasan: %v", err)
	}

	completed, err := orderUC.UpdateOrderStatus(ctx, order.ID, 2, usecase.UpdateOrderStatusRequest{
		NewStatus: domain.StatusSelesai,
	})
	if err != nil || completed.Status != domain.StatusSelesai {
		t.Fatalf("gagal menyelesaikan order: %v", err)
	}
}
