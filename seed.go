package main

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/wahyujatirestu/task-management-server/model"
	"github.com/wahyujatirestu/task-management-server/repository"
	"github.com/wahyujatirestu/task-management-server/utils/security"
)

func strPtr(s string) *string {
	return &s
}

func SeedInitialAdmin(userRepo repository.UserRepository) {
    ctx := context.Background()
    adminEmail := "admin@djatify.com"
    adminUsername := "superadmin"

    log.Println("[SEED] Checking existing admin by email:", adminEmail)
    existing, err := userRepo.FindByEmail(ctx, adminEmail)
    if err != nil {
        log.Printf("[SEED] Error checking email: %v", err)
    }
    if existing != nil {
        log.Println("[SEED] Admin already exists (by email). Skipping seed.")
        return
    }

    log.Println("[SEED] Checking existing admin by username:", adminUsername)
    existing2, err := userRepo.FindByUsername(ctx, adminUsername)
    if err != nil {
        log.Printf("[SEED] Error checking username: %v", err)
    }
    if existing2 != nil {
        log.Println("[SEED] Admin already exists (by username). Skipping seed.")
        return
    }

    password, err := security.GeneratePasswordHash("superadmin123")
    if err != nil {
        log.Fatalf("[SEED] Failed to hash password: %v", err)
    }

    admin := &model.User{
        ID:                  uuid.New().String(),
        Username:            adminUsername,
        Name:                strPtr("Super Admin"),
        Email:               adminEmail,
        Password:            password,
        Role:                strPtr("admin"),
        SystemRole:          "SUPER_ADMIN",
        Country:             strPtr("Indonesia"),
        OnboardingCompleted: true,
        CreatedAt:           time.Now(),
        UpdatedAt:           time.Now(),
    }

    log.Println("[SEED] Creating admin user:", admin.Email)
    if err := userRepo.CreateWithRole(ctx, admin); err != nil {
        log.Fatalf("[SEED] Failed to create initial admin: %v", err)
    }

    log.Println("[SEED] Initial admin seeded successfully!")
}

