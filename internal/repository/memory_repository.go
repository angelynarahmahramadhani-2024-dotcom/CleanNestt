package repository

import (
	"context"
	"cleannest/internal/domain"
	"cleannest/pkg/security"
	"sort"
	"sync"
	"time"
)

type MemoryStore struct {
	mu          sync.RWMutex
	users       map[int64]*domain.User
	userByEmail map[string]*domain.User
	customers   map[int64]*domain.Customer
	services    map[int64]*domain.Service
	orders      map[int64]*domain.Order
	orderByCode map[string]*domain.Order
	orderItems  map[int64][]domain.OrderItem
	orderLogs   map[int64][]domain.OrderStatusLog
	payments    map[int64]*domain.Payment

	nextUserID     int64
	nextCustomerID int64
	nextServiceID  int64
	nextOrderID    int64
	nextItemID     int64
	nextLogID      int64
	nextPaymentID  int64
}

func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{
		users:          make(map[int64]*domain.User),
		userByEmail:    make(map[string]*domain.User),
		customers:      make(map[int64]*domain.Customer),
		services:       make(map[int64]*domain.Service),
		orders:         make(map[int64]*domain.Order),
		orderByCode:    make(map[string]*domain.Order),
		orderItems:     make(map[int64][]domain.OrderItem),
		orderLogs:      make(map[int64][]domain.OrderStatusLog),
		payments:       make(map[int64]*domain.Payment),
		nextUserID:     1,
		nextCustomerID: 1,
		nextServiceID:  1,
		nextOrderID:    1,
		nextItemID:     1,
		nextLogID:      1,
		nextPaymentID:  1,
	}
	store.seedInitialData()
	return store
}

func (s *MemoryStore) seedInitialData() {
	now := time.Now()

	// Seed Users (password: password123)
	defaultPasswordHash, _ := security.HashPassword("password123")
	admin := &domain.User{
		ID:           s.nextUserID,
		Name:         "Admin CleanNest",
		Email:        "admin@cleannest.com",
		PasswordHash: defaultPasswordHash,
		Role:         domain.RoleAdmin,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.users[admin.ID] = admin
	s.userByEmail[admin.Email] = admin
	s.nextUserID++

	cashier := &domain.User{
		ID:           s.nextUserID,
		Name:         "Budi Kasir",
		Email:        "kasir@cleannest.com",
		PasswordHash: defaultPasswordHash,
		Role:         domain.RoleCashier,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.users[cashier.ID] = cashier
	s.userByEmail[cashier.Email] = cashier
	s.nextUserID++

	// Seed Services
	services := []domain.Service{
		// Kiloan
		{Name: "Cuci Setrika Reguler", Category: domain.CategoryKiloan, Unit: domain.UnitKg, PricePerUnit: 7000, MinQty: 3, EstimatedDays: 2, IsActive: true},
		{Name: "Cuci Kering Lipat", Category: domain.CategoryKiloan, Unit: domain.UnitKg, PricePerUnit: 5000, MinQty: 3, EstimatedDays: 2, IsActive: true},
		{Name: "Cuci Setrika Express", Category: domain.CategoryKiloan, Unit: domain.UnitKg, PricePerUnit: 12000, MinQty: 2, EstimatedDays: 1, IsActive: true},
		// Satuan
		{Name: "Bed Cover", Category: domain.CategorySatuan, Unit: domain.UnitPcs, PricePerUnit: 25000, EstimatedDays: 3, IsActive: true},
		{Name: "Jas / Dry Clean", Category: domain.CategorySatuan, Unit: domain.UnitPcs, PricePerUnit: 35000, EstimatedDays: 3, IsActive: true},
		// Khusus
		{Name: "Cuci Sepatu", Category: domain.CategoryKhusus, Unit: domain.UnitPcs, PricePerUnit: 30000, EstimatedDays: 3, IsActive: true},
		{Name: "Cuci Karpet", Category: domain.CategoryKhusus, Unit: domain.UnitM2, PricePerUnit: 15000, EstimatedDays: 4, IsActive: true},
	}
	for _, srv := range services {
		srv.ID = s.nextServiceID
		srv.CreatedAt = now
		s.services[srv.ID] = &srv
		s.nextServiceID++
	}

	// Seed Customer
	cust := &domain.Customer{
		ID:        s.nextCustomerID,
		Name:      "Ahmad Fauzi",
		Phone:     "081234567890",
		Address:   "Jl. Mawar No. 12",
		CreatedAt: now,
	}
	s.customers[cust.ID] = cust
	s.nextCustomerID++
}

// User Repository Implementation
type memoryUserRepository struct {
	store *MemoryStore
}

func NewMemoryUserRepository(store *MemoryStore) domain.UserRepository {
	return &memoryUserRepository{store: store}
}

func (r *memoryUserRepository) Create(ctx context.Context, u *domain.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	if _, exists := r.store.userByEmail[u.Email]; exists {
		return domain.ErrEmailAlreadyExists
	}
	u.ID = r.store.nextUserID
	r.store.nextUserID++
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now

	userCopy := *u
	r.store.users[u.ID] = &userCopy
	r.store.userByEmail[u.Email] = &userCopy
	return nil
}

func (r *memoryUserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	u, exists := r.store.users[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	res := *u
	return &res, nil
}

func (r *memoryUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	u, exists := r.store.userByEmail[email]
	if !exists {
		return nil, domain.ErrNotFound
	}
	res := *u
	return &res, nil
}

func (r *memoryUserRepository) ListCashiers(ctx context.Context) ([]domain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	result := make([]domain.User, 0)
	for _, u := range r.store.users {
		if u.Role == domain.RoleCashier {
			result = append(result, *u)
		}
	}
	return result, nil
}

func (r *memoryUserRepository) Delete(ctx context.Context, id int64) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	u, exists := r.store.users[id]
	if !exists {
		return domain.ErrNotFound
	}
	delete(r.store.userByEmail, u.Email)
	delete(r.store.users, id)
	return nil
}

// Customer Repository Implementation
type memoryCustomerRepository struct {
	store *MemoryStore
}

func NewMemoryCustomerRepository(store *MemoryStore) domain.CustomerRepository {
	return &memoryCustomerRepository{store: store}
}

func (r *memoryCustomerRepository) Create(ctx context.Context, c *domain.Customer) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	c.ID = r.store.nextCustomerID
	r.store.nextCustomerID++
	c.CreatedAt = time.Now()

	cCopy := *c
	r.store.customers[c.ID] = &cCopy
	return nil
}

func (r *memoryCustomerRepository) GetByID(ctx context.Context, id int64) (*domain.Customer, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	c, exists := r.store.customers[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	cCopy := *c
	return &cCopy, nil
}

func (r *memoryCustomerRepository) GetByUserID(ctx context.Context, userID int64) (*domain.Customer, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	for _, c := range r.store.customers {
		if c.UserID != nil && *c.UserID == userID {
			cCopy := *c
			return &cCopy, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *memoryCustomerRepository) GetByPhone(ctx context.Context, phone string) (*domain.Customer, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	for _, c := range r.store.customers {
		if c.Phone == phone {
			cCopy := *c
			return &cCopy, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *memoryCustomerRepository) List(ctx context.Context, limit, offset int) ([]domain.Customer, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	result := make([]domain.Customer, 0)
	for _, c := range r.store.customers {
		result = append(result, *c)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID > result[j].ID
	})

	if offset >= len(result) {
		return []domain.Customer{}, nil
	}
	end := offset + limit
	if end > len(result) || limit <= 0 {
		end = len(result)
	}
	return result[offset:end], nil
}

func (r *memoryCustomerRepository) Update(ctx context.Context, c *domain.Customer) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	existing, exists := r.store.customers[c.ID]
	if !exists {
		return domain.ErrNotFound
	}
	existing.Name = c.Name
	existing.Phone = c.Phone
	existing.Address = c.Address
	return nil
}

// Service Repository Implementation
type memoryServiceRepository struct {
	store *MemoryStore
}

func NewMemoryServiceRepository(store *MemoryStore) domain.ServiceRepository {
	return &memoryServiceRepository{store: store}
}

func (r *memoryServiceRepository) Create(ctx context.Context, s *domain.Service) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	s.ID = r.store.nextServiceID
	r.store.nextServiceID++
	s.CreatedAt = time.Now()

	sCopy := *s
	r.store.services[s.ID] = &sCopy
	return nil
}

func (r *memoryServiceRepository) GetByID(ctx context.Context, id int64) (*domain.Service, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	s, exists := r.store.services[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	sCopy := *s
	return &sCopy, nil
}

func (r *memoryServiceRepository) List(ctx context.Context, activeOnly bool) ([]domain.Service, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	result := make([]domain.Service, 0)
	for _, s := range r.store.services {
		if !activeOnly || s.IsActive {
			result = append(result, *s)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func (r *memoryServiceRepository) Update(ctx context.Context, s *domain.Service) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	existing, exists := r.store.services[s.ID]
	if !exists {
		return domain.ErrNotFound
	}
	existing.Name = s.Name
	existing.Category = s.Category
	existing.Unit = s.Unit
	existing.PricePerUnit = s.PricePerUnit
	existing.MinQty = s.MinQty
	existing.EstimatedDays = s.EstimatedDays
	existing.IsActive = s.IsActive
	return nil
}

func (r *memoryServiceRepository) Delete(ctx context.Context, id int64) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	if _, exists := r.store.services[id]; !exists {
		return domain.ErrNotFound
	}
	delete(r.store.services, id)
	return nil
}

// Order Repository Implementation
type memoryOrderRepository struct {
	store *MemoryStore
}

func NewMemoryOrderRepository(store *MemoryStore) domain.OrderRepository {
	return &memoryOrderRepository{store: store}
}

func (r *memoryOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	now := time.Now()
	order.ID = r.store.nextOrderID
	r.store.nextOrderID++
	order.CreatedAt = now
	order.UpdatedAt = now

	// Customer name lookup
	if cust, exists := r.store.customers[order.CustomerID]; exists {
		order.CustomerName = cust.Name
	}
	// Cashier name lookup
	if cash, exists := r.store.users[order.CashierID]; exists {
		order.CashierName = cash.Name
	}

	for i := range order.Items {
		order.Items[i].ID = r.store.nextItemID
		r.store.nextItemID++
		order.Items[i].OrderID = order.ID
		if srv, exists := r.store.services[order.Items[i].ServiceID]; exists {
			order.Items[i].ServiceName = srv.Name
		}
	}
	r.store.orderItems[order.ID] = append([]domain.OrderItem(nil), order.Items...)

	initialLog := domain.OrderStatusLog{
		ID:        r.store.nextLogID,
		OrderID:   order.ID,
		OldStatus: "-",
		NewStatus: order.Status,
		ChangedBy: order.CashierID,
		Note:      "Pesanan dibuat",
		ChangedAt: now,
	}
	r.store.nextLogID++
	r.store.orderLogs[order.ID] = []domain.OrderStatusLog{initialLog}
	order.Logs = []domain.OrderStatusLog{initialLog}

	orderCopy := *order
	r.store.orders[order.ID] = &orderCopy
	r.store.orderByCode[order.OrderCode] = &orderCopy
	return nil
}

func (r *memoryOrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	o, exists := r.store.orders[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	res := *o
	res.Items = r.store.orderItems[id]
	res.Logs = r.store.orderLogs[id]
	return &res, nil
}

func (r *memoryOrderRepository) GetByCode(ctx context.Context, orderCode string) (*domain.Order, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	o, exists := r.store.orderByCode[orderCode]
	if !exists {
		return nil, domain.ErrNotFound
	}
	res := *o
	res.Items = r.store.orderItems[o.ID]
	res.Logs = r.store.orderLogs[o.ID]
	return &res, nil
}

func (r *memoryOrderRepository) List(ctx context.Context, filter domain.OrderFilter) ([]domain.Order, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	result := make([]domain.Order, 0)
	for _, o := range r.store.orders {
		if filter.Status != nil && o.Status != *filter.Status {
			continue
		}
		if filter.CustomerID != nil && o.CustomerID != *filter.CustomerID {
			continue
		}
		if filter.StartDate != nil && o.CreatedAt.Before(*filter.StartDate) {
			continue
		}
		if filter.EndDate != nil && o.CreatedAt.After(*filter.EndDate) {
			continue
		}
		oCopy := *o
		result = append(result, oCopy)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID > result[j].ID
	})

	if filter.Offset >= len(result) {
		return []domain.Order{}, nil
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	end := filter.Offset + limit
	if end > len(result) {
		end = len(result)
	}
	return result[filter.Offset:end], nil
}

func (r *memoryOrderRepository) UpdateStatus(ctx context.Context, id int64, newStatus domain.OrderStatus) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	o, exists := r.store.orders[id]
	if !exists {
		return domain.ErrNotFound
	}
	o.Status = newStatus
	o.UpdatedAt = time.Now()
	if byCode, existsCode := r.store.orderByCode[o.OrderCode]; existsCode {
		byCode.Status = newStatus
		byCode.UpdatedAt = o.UpdatedAt
	}
	return nil
}

func (r *memoryOrderRepository) UpdatePayment(ctx context.Context, id int64, paidAmount float64, paymentStatus domain.PaymentStatus) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	o, exists := r.store.orders[id]
	if !exists {
		return domain.ErrNotFound
	}
	o.PaidAmount = paidAmount
	o.PaymentStatus = paymentStatus
	o.UpdatedAt = time.Now()
	if byCode, existsCode := r.store.orderByCode[o.OrderCode]; existsCode {
		byCode.PaidAmount = paidAmount
		byCode.PaymentStatus = paymentStatus
		byCode.UpdatedAt = o.UpdatedAt
	}
	return nil
}

func (r *memoryOrderRepository) CreateStatusLog(ctx context.Context, log *domain.OrderStatusLog) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	log.ID = r.store.nextLogID
	r.store.nextLogID++
	log.ChangedAt = time.Now()

	if u, exists := r.store.users[log.ChangedBy]; exists {
		log.ChangedByName = u.Name
	}
	r.store.orderLogs[log.OrderID] = append(r.store.orderLogs[log.OrderID], *log)
	return nil
}

func (r *memoryOrderRepository) GetStatusLogs(ctx context.Context, orderID int64) ([]domain.OrderStatusLog, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	logs := r.store.orderLogs[orderID]
	result := make([]domain.OrderStatusLog, len(logs))
	copy(result, logs)
	return result, nil
}

// Payment Repository Implementation
type memoryPaymentRepository struct {
	store *MemoryStore
}

func NewMemoryPaymentRepository(store *MemoryStore) domain.PaymentRepository {
	return &memoryPaymentRepository{store: store}
}

func (r *memoryPaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	p.ID = r.store.nextPaymentID
	r.store.nextPaymentID++
	p.PaidAt = time.Now()

	if u, exists := r.store.users[p.ReceivedBy]; exists {
		p.ReceivedByName = u.Name
	}

	pCopy := *p
	r.store.payments[p.ID] = &pCopy
	return nil
}

func (r *memoryPaymentRepository) GetByID(ctx context.Context, id int64) (*domain.Payment, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	p, exists := r.store.payments[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	pCopy := *p
	return &pCopy, nil
}

func (r *memoryPaymentRepository) ListByOrderID(ctx context.Context, orderID int64) ([]domain.Payment, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	result := make([]domain.Payment, 0)
	for _, p := range r.store.payments {
		if p.OrderID == orderID {
			result = append(result, *p)
		}
	}
	return result, nil
}

func (r *memoryPaymentRepository) GetRevenueReport(ctx context.Context, start, end time.Time) (*domain.RevenueSummary, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	summary := &domain.RevenueSummary{
		StartDate: start,
		EndDate:   end,
		ByMethod:  make(map[domain.PaymentMethod]float64),
	}

	orderIDs := make(map[int64]bool)
	for _, p := range r.store.payments {
		if (p.PaidAt.After(start) || p.PaidAt.Equal(start)) && (p.PaidAt.Before(end) || p.PaidAt.Equal(end)) {
			summary.TotalRevenue += p.Amount
			orderIDs[p.OrderID] = true
			summary.ByMethod[p.Method] += p.Amount
		}
	}
	summary.TotalOrders = int64(len(orderIDs))
	return summary, nil
}
