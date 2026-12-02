package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	apprepo "github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserContactRequired     = errors.New("at least one of email or phone is required")
	ErrUserCredentialsRequired = errors.New("username and password are required")
	ErrUsernameAlreadyExists   = ErrUserUsernameExists
	ErrEmailAlreadyExists      = ErrUserEmailExists
	ErrPhoneAlreadyExists      = errors.New("phone already exists")
	ErrUserAlreadyExists       = apprepo.ErrUserAlreadyExists
)

// NewOrgProvisioningUserService exposes the local organization user operations
// while leaving the ordinary authentication interface unchanged.
func NewOrgProvisioningUserService(users interfaces.UserService) (interfaces.OrgProvisioningUserService, error) {
	provisioning, ok := users.(interfaces.OrgProvisioningUserService)
	if !ok {
		return nil, fmt.Errorf("organization provisioning user service is unavailable")
	}
	return provisioning, nil
}

func (s *userService) GetUserByPhone(ctx context.Context, phone string) (*types.User, error) {
	repo, ok := s.userRepo.(interface {
		GetUserByPhone(context.Context, string) (*types.User, error)
	})
	if !ok {
		return nil, fmt.Errorf("phone lookup is unavailable")
	}
	return repo.GetUserByPhone(ctx, phone)
}

func (s *userService) CreateUserByAdmin(ctx context.Context, req *types.CreateUserInOrgRequest, tenantID uint64) (*types.User, error) {
	logger.Info(ctx, "Admin creating a new user")

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	req.Phone = strings.TrimSpace(req.Phone)

	if req.Email == "" && req.Phone == "" {
		return nil, ErrUserContactRequired
	}
	if req.Username == "" || req.Password == "" {
		return nil, ErrUserCredentialsRequired
	}
	if err := ValidatePasswordPolicy(req.Password, s.complexPasswordEnabled(ctx)); err != nil {
		return nil, err
	}

	existingUser, _ := s.userRepo.GetUserByUsername(ctx, req.Username)
	if existingUser != nil {
		return nil, ErrUsernameAlreadyExists
	}
	if req.Email != "" {
		existingUser, _ = s.userRepo.GetUserByEmail(ctx, req.Email)
		if existingUser != nil {
			return nil, ErrEmailAlreadyExists
		}
	}
	if req.Phone != "" {
		existingUser, _ = s.GetUserByPhone(ctx, req.Phone)
		if existingUser != nil {
			return nil, ErrPhoneAlreadyExists
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Errorf(ctx, "Failed to hash password: %v", err)
		return nil, errors.New("failed to process password")
	}

	id := uuid.NewString()
	email := req.Email
	if email == "" {
		email = id + "@phone-only.invalid"
	}
	user := &types.User{
		ID:           id,
		Username:     req.Username,
		Email:        email,
		Phone:        req.Phone,
		PasswordHash: string(hashedPassword),
		TenantID:     tenantID,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		logger.Errorf(ctx, "Failed to create user: %v", err)
		if isUniqueViolation(err) {
			msg := strings.ToLower(err.Error())
			switch {
			case strings.Contains(msg, "idx_users_username_active_unique"),
				strings.Contains(msg, "users.username"),
				strings.Contains(msg, "users_username_key"):
				return nil, ErrUsernameAlreadyExists
			case strings.Contains(msg, "idx_users_email_active_unique"),
				strings.Contains(msg, "users.email"),
				strings.Contains(msg, "users_email_key"):
				return nil, ErrEmailAlreadyExists
			case strings.Contains(msg, "idx_users_phone_active_unique"),
				strings.Contains(msg, "idx_users_phone_unique"),
				strings.Contains(msg, "users.phone"):
				return nil, ErrPhoneAlreadyExists
			default:
				return nil, ErrUserAlreadyExists
			}
		}
		return nil, errors.New("failed to create user")
	}

	logger.Info(ctx, "User created by admin successfully")
	return user, nil
}
