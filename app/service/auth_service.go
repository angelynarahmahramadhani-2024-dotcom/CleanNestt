package service

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/helper"
)

type AuthService struct {
	userRepo     *repository.UserRepository
	customerRepo *repository.CustomerRepository
	txManager    *repository.TxManager
	jwtMgr       *helper.JWTManager
	logger       *slog.Logger
}

func NewAuthService(
	userRepo *repository.UserRepository,
	customerRepo *repository.CustomerRepository,
	txManager *repository.TxManager,
	jwtMgr *helper.JWTManager,
	logger *slog.Logger,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		customerRepo: customerRepo,
		txManager:    txManager,
		jwtMgr:       jwtMgr,
		logger:       logger,
	}
}

func (s *AuthService) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	req.Address = strings.TrimSpace(req.Address)

	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	existing, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Error("register: gagal cek email", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if existing != nil {
		return helper.Conflict("email sudah terdaftar")
	}

	hash, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.Internal(err)
	}

	user := &model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         model.RoleCustomer,
	}
	customer := &model.Customer{
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	}

	err = s.txManager.WithTx(ctx, func(tx pgx.Tx) error {
		if err := s.userRepo.CreateWithDB(ctx, tx, user); err != nil {
			return err
		}
		customer.UserID = &user.ID
		return s.customerRepo.CreateWithDB(ctx, tx, customer)
	})
	if err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return helper.Conflict("email sudah terdaftar")
		}
		return helper.Internal(err)
	}

	token, err := s.jwtMgr.GenerateToken(user.ID, user.Role)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Created(c, "registrasi pelanggan berhasil", model.AuthResponse{
		Token:    token,
		User:     *user,
		Customer: customer,
	}, "")
}

func (s *AuthService) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return helper.Internal(err)
	}
	if user == nil || !helper.VerifyPassword(user.PasswordHash, req.Password) {
		return helper.Unauthorized("email atau password salah")
	}

	token, err := s.jwtMgr.GenerateToken(user.ID, user.Role)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "login berhasil", model.AuthResponse{
		Token: token,
		User:  *user,
	})
}

func (s *AuthService) CreateCashier(c *fiber.Ctx) error {
	var req model.CreateCashierRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	existing, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return helper.Internal(err)
	}
	if existing != nil {
		return helper.Conflict("email sudah terdaftar")
	}

	hash, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.Internal(err)
	}

	cashier := &model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         model.RoleCashier,
	}
	if err := s.userRepo.Create(ctx, cashier); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return helper.Conflict("email sudah terdaftar")
		}
		return helper.Internal(err)
	}

	return helper.Created(c, "akun kasir berhasil dibuat", cashier, "")
}

func (s *AuthService) ListCashiers(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	cashiers, err := s.userRepo.ListCashiers(ctx)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "daftar kasir berhasil diambil", cashiers)
}

func (s *AuthService) DeleteCashier(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id kasir tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	if user == nil {
		return helper.NotFound("kasir tidak ditemukan")
	}
	if user.Role != model.RoleCashier {
		return helper.Forbidden("hanya akun kasir yang dapat dihapus")
	}

	if err := s.userRepo.Delete(ctx, id); err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "akun kasir berhasil dihapus", nil)
}
