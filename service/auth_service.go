package service

import (
	"context"
	"errors"
	"fmt"
	// "log"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/wahyujatirestu/task-management-server/dto"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/repository"
	"github.com/wahyujatirestu/task-management-server/utils/security"
	service "github.com/wahyujatirestu/task-management-server/utils/service"
)

// OAuthUserInfo = normalized info dari OAuth provider
type OAuthUserInfo struct {
	Email      string
	Name       string
	ProviderID string
	Image      string
}

// OAuthVerifier verifies provider token -> returns OAuthUserInfo
type OAuthVerifier interface {
	Verify(ctx context.Context, provider string, token string) (OAuthUserInfo, error)
}


// AuthService interface (service layer)
type AuthService interface {
	Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	LoginOAuth(ctx context.Context, provider, providerToken string) (*dto.AuthResponse, error)
	Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.TokenOnlyResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	ChangePassword(ctx context.Context, userID string, req dto.ChangePasswordRequest) error
	CompleteOnboarding(ctx context.Context, userID string, req dto.UpdateProfileRequest) (*dto.UserResponse, error)
	// We do NOT duplicate jwt validation logic here — jwtSvc handles that.
}

type authService struct {
	userRepo         repository.UserRepository
	userProviderRepo repository.UserProviderRepository
	jwtSvc           service.JWTService     // asumsi JWTService ada di package service
	oauth            OAuthVerifier  // optional: nil kalau nggak pakai OAuth
	nowFunc          func() time.Time // for easier testing; default time.Now
}

// Constructor
func NewAuthService(
	userRepo repository.UserRepository,
	userProviderRepo repository.UserProviderRepository,
	jwtSvc service.JWTService,
	oauth OAuthVerifier,
) AuthService {
	return &authService{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		jwtSvc:           jwtSvc,
		oauth:            oauth,
		nowFunc:          time.Now,
	}
}

/*
	Signup:
	- only fields from frontend: username, email, password
	- store password hashed
	- leave onboarding fields empty (onboardingCompleted = false)
*/
func (s *authService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error) {
	
	email := strings.TrimSpace(strings.ToLower(req.Email))
	username := strings.TrimSpace(req.Username)
	
	// check existing email/username
	if u, err := s.userRepo.FindByEmail(ctx, email); err != nil {
		return nil, err
	} else if u != nil {
		return nil, errors.New("email already registered")
	}
	if username != "" {
		if u2, err := s.userRepo.FindByUsername(ctx, username); err != nil {
			return nil, err
		} else if u2 != nil {
			return nil, errors.New("username already taken")
		}
	}

	if strings.TrimSpace(req.Username) == " " {
		return nil, errors.New("username is required")
	}
	if len(username) < 6 {
		return nil, errors.New("username must be at least 6 characters")
	}
	if req.Password != req.ConfirmPassword {
		return nil, errors.New("passwords do not match")
	}
	// hash password
	hash, err := security.GeneratePasswordHash(req.Password)
	if err != nil {
		return nil, err
	}

	// prepare model.User — note we set Password = hash (repo.Create uses it)
	user := &model.User{
		ID:                  uuid.NewString(),
		Email:               email,
		Username:            username,
		Password:            hash,
		SystemRole:          "USER",
		OnboardingCompleted: false,
		CreatedAt:           s.nowFunc(),
		UpdatedAt:           s.nowFunc(),
	}

	// create
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// generate tokens
	uid := uuid.MustParse(user.ID)
	accessToken, err := s.jwtSvc.GenerateAccessToken(uid, user.SystemRole)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwtSvc.GenerateRefreshToken(ctx, uid)
	if err != nil {
		return nil, err
	}

	resp := &dto.AuthResponse{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		SystemRole:   user.SystemRole,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}
	return resp, nil
}

/*
	Login (email/username + password)
	- if user.Password == "" => account created via OAuth only => reject and suggest OAuth login
*/
func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	ident := strings.TrimSpace(req.Identifier)

	user, err := s.userRepo.FindByIdentifier(ctx, ident)
	if err != nil {
		return nil, err
	}
	if user == nil {
		// don't leak which one doesn't exist
		return nil, errors.New("invalid credentials")
	}
	

	// password may be empty for OAuth-only account
	if strings.TrimSpace(user.Password) == "" {
		return nil, errors.New("account has no password, please login with OAuth or set a password")
	}

	ok, verr := security.VerifyPasswordHash(user.Password, req.Password)
	if verr != nil {
		return nil, verr
	}
	if !ok {
		return nil, errors.New("invalid credentials")
	}

	uid := uuid.MustParse(user.ID)
	accessToken, err := s.jwtSvc.GenerateAccessToken(uid, user.SystemRole)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwtSvc.GenerateRefreshToken(ctx, uid)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		SystemRole:   user.SystemRole,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *authService) LoginOAuth(ctx context.Context, provider string, providerToken string) (*dto.AuthResponse, error) {
    if s.oauth == nil {
        return nil, errors.New("oauth verifier not configured")
    }
    info, err := s.oauth.Verify(ctx, provider, providerToken)
    if err != nil {
        return nil, err
    }

    up, err := s.userProviderRepo.FindByProvider(ctx, provider, info.ProviderID)
    if err != nil {
        return nil, err
    }

    var user *model.User
    if up != nil {
        // user sudah pernah login dengan provider ini
        user, err = s.userRepo.FindByID(ctx, up.UserID)
        if err != nil {
            return nil, err
        }
        if user == nil {
            return nil, errors.New("linked user not found")
        }
    } else {
        // coba cari user berdasarkan email kalau ada
        if info.Email != "" {
            user, err = s.userRepo.FindByEmail(ctx, info.Email)
            if err != nil {
                return nil, err
            }
        }

        if user == nil {
            // bikin user baru
            newID := uuid.New().String()
            user = &model.User{
                ID:                  newID,
                Name:                &info.Name,
                Email:               info.Email,
                Username:            fmt.Sprintf("%s_%s", provider, info.ProviderID),
                Password:            "", // kosong karena login via OAuth
                SystemRole:          "USER",
                OnboardingCompleted: false,
                CreatedAt:           s.nowFunc(),
                UpdatedAt:           s.nowFunc(),
            }
            if info.Image != "" {
                user.Image = &info.Image
            }
            if err := s.userRepo.Create(ctx, user); err != nil {
                return nil, err
            }
        }

        // simpan mapping provider → user
        newUP := &model.UserProvider{
            ID:         uuid.New().String(),
            UserID:     user.ID,
            Provider:   provider,
            ProviderID: info.ProviderID,
            CreatedAt:  s.nowFunc(),
            UpdatedAt:  s.nowFunc(),
        }
        if err := s.userProviderRepo.Create(ctx, newUP); err != nil {
            return nil, err
        }
    }
	fmt.Printf("[DEBUG] user.ID=%s role=%s\n", user.ID, user.SystemRole)

    uid := uuid.MustParse(user.ID)
    accessToken, err := s.jwtSvc.GenerateAccessToken(uid, user.SystemRole)
    if err != nil {
        return nil, err
    }
    refreshToken, err := s.jwtSvc.GenerateRefreshToken(ctx, uid)
    if err != nil {
        return nil, err
    }

    return &dto.AuthResponse{
        ID:           user.ID,
        Username:     user.Username,
        Email:        user.Email,
        SystemRole:   user.SystemRole,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
    }, nil
}


/*
	Refresh: validate refresh token via jwtSvc then issue new access token.
	(If you want rotation: revoke old token & generate new refresh token here)
*/
func (s *authService) Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.TokenOnlyResponse, error) {
	claims, err := s.jwtSvc.ValidateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	uid := uuid.MustParse(claims.UserId)

	accessToken, err := s.jwtSvc.GenerateAccessToken(uid, claims.Role)
	if err != nil {
		return nil, err
	}

	return &dto.TokenOnlyResponse{
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken, // or rotate & return new one
	}, nil
}

// Logout: revoke refresh token (by token string)
func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	return s.jwtSvc.RevokeRefreshTokenByToken(ctx, refreshToken)
}

/*
	ChangePassword:
	- verify old password (user must have password)
	- set new hashed password
*/
func (s *authService) ChangePassword(ctx context.Context, userID string, req dto.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	if req.NewPassword != req.ConfirmPassword {
		return errors.New("new password and confirm password do not match")
	}

	if strings.TrimSpace(user.Password) == "" {
		return errors.New("account has no password")
	}

	ok, verr := security.VerifyPasswordHash(user.Password, req.OldPassword)
	if verr != nil {
		return verr
	}
	if !ok {
		return errors.New("old password incorrect")
	}

	newHash, err := security.GeneratePasswordHash(req.NewPassword)
	if err != nil {
		return err
	}

	user.Password = newHash
	return s.userRepo.UpdatePassword(ctx, userID, newHash)
}

/*
	CompleteOnboarding:
	- called from frontend onboarding page after signup/login
	- update user's profile fields and set onboardingCompleted = true
*/
func (s *authService) CompleteOnboarding(ctx context.Context, userID string, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Map DTO -> model (only fields from onboarding)
	user.Name = &req.Name
	user.IndustryType = &req.IndustryType
	user.Role = &req.Role
	user.Country = &req.Country
	user.About = req.About
	user.Image = req.Image
	user.OnboardingCompleted = true
	user.UpdatedAt = s.nowFunc()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := &dto.UserResponse{
		ID:                  user.ID,
		Name:                *user.Name,
		Email:               user.Email,
		IndustryType:        strOrEmpty(user.IndustryType),
		Role:                strOrEmpty(user.Role),
		Country:             strOrEmpty(user.Country),
		About:               user.About,
		Image:               user.Image,
		OnboardingCompleted: user.OnboardingCompleted,
		CreatedAt:           user.CreatedAt,
		UpdatedAt:           user.UpdatedAt,
	}
	return resp, nil
}


func strOrEmpty(p *string) string {
    if p == nil {
        return ""
    }
    return *p
}