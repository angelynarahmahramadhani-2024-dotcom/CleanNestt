package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/helper"
)

const serviceCatalogCacheKey = "cleannest:services:active"

type ServiceCatalogService struct {
	serviceRepo *repository.ServiceRepository
	rdb         *redis.Client
	logger      *slog.Logger
}

func NewServiceCatalogService(
	serviceRepo *repository.ServiceRepository,
	rdb *redis.Client,
	logger *slog.Logger,
) *ServiceCatalogService {
	return &ServiceCatalogService{
		serviceRepo: serviceRepo,
		rdb:         rdb,
		logger:      logger,
	}
}

func (s *ServiceCatalogService) List(c *fiber.Ctx) error {
	activeOnly := c.Query("active_only") != "false"

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	// Cache-aside di Redis untuk katalog layanan aktif
	if activeOnly && s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, serviceCatalogCacheKey).Bytes(); err == nil {
			var services []model.Service
			if json.Unmarshal(cached, &services) == nil {
				return helper.Success(c, fiber.StatusOK, "daftar layanan laundry (cache)", services)
			}
		}
	}

	services, err := s.serviceRepo.List(ctx, activeOnly)
	if err != nil {
		return helper.Internal(err)
	}

	if activeOnly && s.rdb != nil {
		if raw, err := json.Marshal(services); err == nil {
			_ = s.rdb.Set(ctx, serviceCatalogCacheKey, raw, 5*time.Minute).Err()
		}
	}

	return helper.Success(c, fiber.StatusOK, "daftar layanan laundry", services)
}

func (s *ServiceCatalogService) Create(c *fiber.Ctx) error {
	var req model.CreateServiceRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	srv := &model.Service{
		Name:          req.Name,
		Category:      req.Category,
		Unit:          req.Unit,
		PricePerUnit:  req.PricePerUnit,
		MinQty:        req.MinQty,
		EstimatedDays: req.EstimatedDays,
		IsActive:      isActive,
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	if err := s.serviceRepo.Create(ctx, srv); err != nil {
		return helper.Internal(err)
	}
	s.invalidateCache(ctx)

	return helper.Created(c, "layanan laundry berhasil ditambahkan", srv, "")
}

func (s *ServiceCatalogService) Update(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id layanan tidak valid")
	}

	var req model.UpdateServiceRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	srv, err := s.serviceRepo.FindByID(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	if srv == nil {
		return helper.NotFound("layanan tidak ditemukan")
	}

	if req.Name != "" {
		srv.Name = strings.TrimSpace(req.Name)
	}
	if req.Category != nil {
		srv.Category = *req.Category
	}
	if req.Unit != nil {
		srv.Unit = *req.Unit
	}
	if req.PricePerUnit != nil {
		srv.PricePerUnit = *req.PricePerUnit
	}
	if req.MinQty != nil {
		srv.MinQty = *req.MinQty
	}
	if req.EstimatedDays != nil {
		srv.EstimatedDays = *req.EstimatedDays
	}
	if req.IsActive != nil {
		srv.IsActive = *req.IsActive
	}

	if err := s.serviceRepo.Update(ctx, srv); err != nil {
		return helper.Internal(err)
	}
	s.invalidateCache(ctx)

	return helper.Success(c, fiber.StatusOK, "layanan laundry berhasil diperbarui", srv)
}

func (s *ServiceCatalogService) Delete(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id layanan tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	err := s.serviceRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("layanan tidak ditemukan")
		}
		if errors.Is(err, repository.ErrServiceInUse) {
			return helper.Conflict(err.Error())
		}
		return helper.Internal(err)
	}
	s.invalidateCache(ctx)

	return helper.Success(c, fiber.StatusOK, "layanan laundry berhasil dihapus", nil)
}

func (s *ServiceCatalogService) invalidateCache(ctx context.Context) {
	if s.rdb == nil {
		return
	}
	_ = s.rdb.Del(ctx, serviceCatalogCacheKey).Err()
}
