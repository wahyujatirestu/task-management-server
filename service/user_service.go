package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/repository"
	"github.com/wahyujatirestu/task-management-server/utils/security"
)

// --- Request types khusus service (boleh diletakkan di dto kalau mau) ---

type CreateUserRequest struct {
	Email      string
	Username   string
	Password   string // plain password -> will be hashed
	SystemRole string // optional: if empty DB default ('USER') will be used / or set explicitly
}

type Pagination struct {
	Page  int
	Limit int
	Total int
	// Offset computed internally
}

// --- UserService interface ---

type UserService interface {
	// admin / system
	CreateUser(ctx context.Context, req CreateUserRequest) (*dto.UserResponse, error)
	GetUserByID(ctx context.Context, id string) (*dto.UserResponse, error)
	GetUserByEmail(ctx context.Context, email string) (*dto.UserResponse, error)
	UpdateUserProfile(ctx context.Context, id string, req dto.UpdateProfileRequest) (*dto.UserResponse, error) // onboarding + profile update
	ListUsers(ctx context.Context, search string, page, limit int) ([]dto.UserResponse, Pagination, error)
	DeleteUser(ctx context.Context, id string) error

	// password management
	ChangePasswordByAdmin(ctx context.Context, userID string, newPassword string) error

	// user-provider (OAuth) helpers
	GetUserProviders(ctx context.Context, userID string) ([]model.UserProvider, error)
	LinkProviderToUser(ctx context.Context, userID, provider, providerID string) error
	UnlinkProvider(ctx context.Context, provider, providerID string) error
}

// --- Implementation ---

type userService struct {
	userRepo         repository.UserRepository
	userProviderRepo repository.UserProviderRepository
	nowFunc          func() time.Time
}

// Constructor
func NewUserService(u repository.UserRepository, up repository.UserProviderRepository) UserService {
	return &userService{
		userRepo:         u,
		userProviderRepo: up,
		nowFunc:          time.Now,
	}
}

// --- Helpers ---

func mapModelUserToDTO(u *model.User) dto.UserResponse {
	// Make safe conversion from pointer fields to string (DTO expects non-pointer strings)
	var name, industryType, role, country string
	if u.Name != nil {
		name = strings.TrimSpace(*u.Name)
	}
	if u.IndustryType != nil {
		industryType = strings.TrimSpace(*u.IndustryType)
	}
	if u.Role != nil {
		role = strings.TrimSpace(*u.Role)
	}
	if u.Country != nil {
		country = strings.TrimSpace(*u.Country)
	}

	return dto.UserResponse{
		ID:                  u.ID,
		Name:                name,
		Email:               u.Email,
		IndustryType:        industryType,
		Role:                role,
		Country:             country,
		About:               u.About,
		Image:               u.Image,
		OnboardingCompleted: u.OnboardingCompleted,
		CreatedAt:           u.CreatedAt,
		UpdatedAt:           u.UpdatedAt,
	}
}

func computeOffset(page, limit int) int {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return (page - 1) * limit
}

// --- Methods ---

// CreateUser: create user (admin/system). For frontend signup you probably use AuthService.Signup,
// but this function is useful for admin-created users.
func (s *userService) CreateUser(ctx context.Context, req CreateUserRequest) (*dto.UserResponse, error) {
	// trim + validate basic
	email := strings.TrimSpace(strings.ToLower(req.Email))
	username := strings.TrimSpace(req.Username)
	if email == "" || username == "" {
		return nil, errors.New("email and username are required")
	}

	// uniqueness checks
	if ex, err := s.userRepo.FindByEmail(ctx, email); err != nil {
		return nil, err
	} else if ex != nil {
		return nil, errors.New("email already registered")
	}
	if ex2, err := s.userRepo.FindByUsername(ctx, username); err != nil {
		return nil, err
	} else if ex2 != nil {
		return nil, errors.New("username already taken")
	}

	// hash password if provided
	var hash string
	if strings.TrimSpace(req.Password) != "" {
		h, err := security.GeneratePasswordHash(req.Password)
		if err != nil {
			return nil, err
		}
		hash = h
	}

	// build model user
	user := &model.User{
		Email:               email,
		Username:            username,
		OnboardingCompleted: false,
		CreatedAt:           s.nowFunc(),
		UpdatedAt:           s.nowFunc(),
	}

	// if admin set systemRole, set it on struct so we can return it / use it (DB has default if empty)
	if strings.TrimSpace(req.SystemRole) != "" {
		user.SystemRole = req.SystemRole
	}

	// set password hash directly into model so Create() stores it
	user.Password = hash

	// create via repo (repo is responsible for RETURNING id, createdAt, updatedAt, systemRole if implemented)
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	res := mapModelUserToDTO(user)
	return &res, nil
}

// GetUserByID
func (s *userService) GetUserByID(ctx context.Context, id string) (*dto.UserResponse, error) {
	u, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, nil
	}
	res := mapModelUserToDTO(u)
	return &res, nil
}

// GetUserByEmail
func (s *userService) GetUserByEmail(ctx context.Context, email string) (*dto.UserResponse, error) {
	u, err := s.userRepo.FindByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, nil
	}
	r := mapModelUserToDTO(u)
	return &r, nil
}

// UpdateUserProfile: used also for onboarding (updates name, country, industryType, role, about, image)
// It accepts dto.UpdateProfileRequest (which matches frontend onboarding fields).
func (s *userService) UpdateUserProfile(ctx context.Context, id string, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if strings.TrimSpace(req.Name) == " " {
		return nil, errors.New("name is required")
	}
	if strings.TrimSpace(req.IndustryType) == " " {
		return nil, errors.New("industry type is required")
	}
	if strings.TrimSpace(req.Role) == " " {
		return nil, errors.New("role is required")
	}
	if strings.TrimSpace(req.Country) == " " {
		return nil, errors.New("country is required")
	}


	// map fields into model pointers (since model.User uses *string)
	user.Name = &req.Name
	user.IndustryType = &req.IndustryType
	user.Role = &req.Role
	user.Country = &req.Country
	user.About = req.About // pointer already in DTO
	user.Image = req.Image // pointer already in DTO
	user.OnboardingCompleted = true
	user.UpdatedAt = s.nowFunc()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	r := mapModelUserToDTO(user)
	return &r, nil
}

func (s *userService) ListUsers(ctx context.Context, search string, page, limit int) ([]dto.UserResponse, Pagination, error) {
    if page <= 0 {
        page = 1
    }
    if limit <= 0 {
        limit = 20
    }
    offset := computeOffset(page, limit)

    users, err := s.userRepo.FindAll(ctx, search, limit, offset)
    if err != nil {
        return nil, Pagination{}, err
    }

    total, err := s.userRepo.Count(ctx, search)
    if err != nil {
        return nil, Pagination{}, err
    }

    res := make([]dto.UserResponse, 0, len(users))
    for _, u := range users {
        tmp := mapModelUserToDTO(&u)
        res = append(res, tmp)
    }

    p := Pagination{
        Page:  page,
        Limit: limit,
        Total: total,
    }
    return res, p, nil
}
// DeleteUser
func (s *userService) DeleteUser(ctx context.Context, id string) error {
	// we could add business checks (e.g. cannot delete last SUPER_ADMIN) here
	return s.userRepo.Delete(ctx, id)
}

// ChangePasswordByAdmin: admin resets password for user
func (s *userService) ChangePasswordByAdmin(ctx context.Context, userID string, newPassword string) error {
	if strings.TrimSpace(newPassword) == "" {
		return errors.New("new password required")
	}
	hash, err := security.GeneratePasswordHash(newPassword)
	if err != nil {
		return err
	}
	return s.userRepo.UpdatePassword(ctx, userID, hash)
}

// GetUserProviders
func (s *userService) GetUserProviders(ctx context.Context, userID string) ([]model.UserProvider, error) {
	return s.userProviderRepo.FindByUserID(ctx, userID)
}

// LinkProviderToUser: create mapping user->provider
// It will ignore duplicates if your repo.Create handles unique constraint (or return an error)
func (s *userService) LinkProviderToUser(ctx context.Context, userID, provider, providerID string) error {
	// sanity checks
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(provider) == "" || strings.TrimSpace(providerID) == "" {
		return errors.New("invalid parameters")
	}
	up := &model.UserProvider{
		UserID:     userID,
		Provider:   provider,
		ProviderID: providerID,
		CreatedAt:  s.nowFunc(),
		UpdatedAt:  s.nowFunc(),
	}
	return s.userProviderRepo.Create(ctx, up)
}

// UnlinkProvider: remove mapping. You can decide whether to accept provider+providerID or mapping id.
// Here we remove by provider+providerID for safety.
func (s *userService) UnlinkProvider(ctx context.Context, provider, providerID string) error {
	// first find mapping
	up, err := s.userProviderRepo.FindByProvider(ctx, provider, providerID)
	if err != nil {
		return err
	}
	if up == nil {
		return errors.New("provider mapping not found")
	}
	return s.userProviderRepo.Delete(ctx, up.ID)
}
