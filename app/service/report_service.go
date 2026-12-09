package service

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"cleannest/app/repository"
	"cleannest/helper"
)

type ReportService struct {
	paymentRepo *repository.PaymentRepository
	logger      *slog.Logger
}

func NewReportService(paymentRepo *repository.PaymentRepository, logger *slog.Logger) *ReportService {
	return &ReportService{paymentRepo: paymentRepo, logger: logger}
}

func (s *ReportService) Daily(c *fiber.Ctx) error {
	targetDate := time.Now()
	if dateStr := c.Query("date"); dateStr != "" {
		if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
			targetDate = parsed
		}
	}

	start := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, targetDate.Location())
	end := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 23, 59, 59, 999999999, targetDate.Location())

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	summary, err := s.paymentRepo.GetRevenueReport(ctx, start, end)
	if err != nil {
		s.logger.Error("daily report failed", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "laporan pendapatan harian", summary)
}

func (s *ReportService) Monthly(c *fiber.Ctx) error {
	now := time.Now()
	year := now.Year()
	month := now.Month()

	if yStr := c.Query("year"); yStr != "" {
		if y, err := strconv.Atoi(yStr); err == nil {
			year = y
		}
	}
	if mStr := c.Query("month"); mStr != "" {
		if m, err := strconv.Atoi(mStr); err == nil && m >= 1 && m <= 12 {
			month = time.Month(m)
		}
	}

	start := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, 0).Add(-time.Nanosecond)

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	summary, err := s.paymentRepo.GetRevenueReport(ctx, start, end)
	if err != nil {
		s.logger.Error("monthly report failed", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "laporan pendapatan bulanan", summary)
}
