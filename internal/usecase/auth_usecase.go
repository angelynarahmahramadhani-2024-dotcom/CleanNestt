package usecase

import (
	"context"
	"strings"
	"time"

	"cleannest/internal/domain"
	"cleannest/pkg/jwt"
	"cleannest/pkg/security"
)

type AuthUsecase interface {
	RegisterCustomer(ctx context.Context, req RegisterCustomerRequest) (*domain.User, *domain.Customer, string, error)
	Login(ctx context.Context, email, password string) (string, *domain.User, error)
	CreateCashier(ctx context.Context, req CreateCashierRequest) (*domain.User, error)
	ListCashiers(ctx context.Context) ([]domain.User, error)
	DeleteCashier(ctx context.Context, id int64) error
	ValidateToken(tokenString string) (*TokenClaims, error)
}

// TokenClaims merepresentasikan payload klaim JWT pengguna.
type TokenClaims = jwt.Claims

type RegisterCustomerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

type CreateCashierRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authUsecase struct {
	userRepo     domain.UserRepository
	customerRepo domain.CustomerRepository
	jwtManager   *jwt.Manager
}

func NewAuthUsecase(userRepo domain.UserRepository, customerRepo domain.CustomerRepository, jwtSecret string) AuthUsecase {
	return NewAuthUsecaseWithTTL(userRepo, customerRepo, jwtSecret, 24*time.Hour)
}

func NewAuthUsecaseWithTTL(userRepo domain.UserRepository, customerRepo domain.CustomerRepository, jwtSecret string, ttl time.Duration) AuthUsecase {
	return &authUsecase{
		userRepo:     userRepo,
		customerRepo: customerRepo,
		jwtManager:   jwt.NewManager(jwtSecret, ttl),
	}
}

func (u *authUsecase) ValidateToken(tokenString string) (*TokenClaims, error) {
	claims, err := u.jwtManager.Validate(tokenString)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	return claims, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (u *authUsecase) RegisterCustomer(ctx context.Context, req RegisterCustomerRequest) (*domain.User, *domain.Customer, string, error) {
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.Name)
	phone := strings.TrimSpace(req.Phone)

	if email == "" || req.Password == "" || name == "" || phone == "" {
		return nil, nil, "", domain.ErrInvalidInput
	}

	existing, _ := u.userRepo.GetByEmail(ctx, email)
	if existing != nil {
		return nil, nil, "", domain.ErrEmailAlreadyExists
	}

	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, nil, "", err
	}

	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         domain.RoleCustomer,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, nil, "", err
	}

	customer := &domain.Customer{
		UserID:  &user.ID,
		Name:    name,
		Phone:   phone,
		Address: strings.TrimSpace(req.Address),
	}
	if err := u.customerRepo.Create(ctx, customer); err != nil {
		_ = u.userRepo.Delete(ctx, user.ID)
		return nil, nil, "", err
	}

	token, err := u.jwtManager.Generate(user)
	if err != nil {
		return nil, nil, "", err
	}

	return user, customer, token, nil
}

func (u *authUsecase) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	cleanEmail := normalizeEmail(email)
	if cleanEmail == "" || password == "" {
		return "", nil, domain.ErrInvalidCredentials
	}

	user, err := u.userRepo.GetByEmail(ctx, cleanEmail)
	if err != nil {
		return "", nil, domain.ErrInvalidCredentials
	}

	if !security.CheckPassword(password, user.PasswordHash) {
		return "", nil, domain.ErrInvalidCredentials
	}

	token, err := u.jwtManager.Generate(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (u *authUsecase) CreateCashier(ctx context.Context, req CreateCashierRequest) (*domain.User, error) {
	email := normalizeEmail(req.Email)
	name := strings.TrimSpace(req.Name)

	if email == "" || req.Password == "" || name == "" {
		return nil, domain.ErrInvalidInput
	}

	existing, _ := u.userRepo.GetByEmail(ctx, email)
	if existing != nil {
		return nil, domain.ErrEmailAlreadyExists
	}

	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         domain.RoleCashier,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *authUsecase) ListCashiers(ctx context.Context) ([]domain.User, error) {
	return u.userRepo.ListCashiers(ctx)
}

func (u *authUsecase) DeleteCashier(ctx context.Context, id int64) error {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user.Role != domain.RoleCashier {
		return domain.ErrForbidden
	}
	return u.userRepo.Delete(ctx, id)
}
