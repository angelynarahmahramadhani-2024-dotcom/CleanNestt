package service

import (
	"log/slog"
	"math"
	"strings"

	"github.com/gofiber/fiber/v2"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/helper"
)

type CustomerService struct {
	customerRepo *repository.CustomerRepository
	logger       *slog.Logger
}

func NewCustomerService(customerRepo *repository.CustomerRepository, logger *slog.Logger) *CustomerService {
	return &CustomerService{customerRepo: customerRepo, logger: logger}
}

func (s *CustomerService) Create(c *fiber.Ctx) error {
	var req model.CreateCustomerRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Address = strings.TrimSpace(req.Address)
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	cust := &model.Customer{
		UserID:  req.UserID,
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	}
	if err := s.customerRepo.Create(ctx, cust); err != nil {
		s.logger.Error("customer create failed", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	return helper.Created(c, "data pelanggan berhasil disimpan", cust, "")
}

func (s *CustomerService) List(c *fiber.Ctx) error {
	q := helper.ParseListQuery(c)
	offset := (q.Page - 1) * q.Limit

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	customers, total, err := s.customerRepo.List(ctx, q.Limit, offset)
	if err != nil {
		return helper.Internal(err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(q.Limit)))
	return helper.SuccessList(c, "daftar pelanggan", customers, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

func (s *CustomerService) Get(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id pelanggan tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	cust, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	if cust == nil {
		return helper.NotFound("pelanggan tidak ditemukan")
	}

	return helper.Success(c, fiber.StatusOK, "detail data pelanggan", cust)
}
