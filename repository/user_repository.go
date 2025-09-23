package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/wahyujatirestu/task-management-server/model"
)

// UserRepository interface → memudahkan untuk di-mock/test
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	CreateWithRole(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
	UpdatePassword(ctx context.Context, id string, hashedPassword string) error
	Delete(ctx context.Context, id string) error

	FindByID(ctx context.Context, id string) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByIdentifier(ctx context.Context, identifier string) (*model.User, error) // email / username
	FindOrCreateOAuthUser(ctx context.Context, provider, providerID, email, name, image string) (*model.User, error)

	FindAll(ctx context.Context, search string, limit, offset int) ([]model.User, error)
	Count(ctx context.Context, search string) (int, error)
}


// userRepo implementasi
type userRepo struct {
	db *sqlx.DB
}

// NewUserRepository constructor
func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepo{db: db}
}


// Create user baru
func (r *userRepo) Create(ctx context.Context, user *model.User) error {
    query := `
        INSERT INTO "User" (id, email, username, password, "onboardingCompleted", "createdAt", "updatedAt", "systemRole")
        VALUES (:id, :email, :username, :password, :onboardingCompleted, :createdAt, :updatedAt, :systemRole)
        RETURNING "id", "createdAt", "updatedAt", "systemRole"
    `
    stmt, err := r.db.PrepareNamedContext(ctx, query)
    if err != nil {
        return err
    }
    defer stmt.Close()

    return stmt.QueryRowxContext(ctx, user).
        Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.SystemRole)
}


func (r *userRepo) CreateWithRole(ctx context.Context, user *model.User) error {
    query := `
        INSERT INTO "User" (email, username, password, "systemRole", "onboardingCompleted")
        VALUES (:email, :username, :password, :systemRole, :onboardingCompleted)
        RETURNING id, "createdAt", "updatedAt", "systemRole"
    `
    stmt, err := r.db.PrepareNamedContext(ctx, query)
    if err != nil {
        return err
    }
    defer stmt.Close()

    return stmt.QueryRowxContext(ctx, user).
        Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.SystemRole)
}


// Update data user
func (r *userRepo) Update(ctx context.Context, user *model.User) error {
	query := `
		UPDATE "User"
		SET name = :name,
			email = :email,
			username = :username,
			about = :about,
			"industryType" = :industryType,
			role = :role,
			country = :country,
			image = :image,
			"onboardingCompleted" = :onboardingCompleted,
			"updatedAt" = now()
		WHERE id = :id
		RETURNING "updatedAt"
	`
	stmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	return stmt.QueryRowxContext(ctx, user).Scan(&user.UpdatedAt)
}



// Update password
func (r *userRepo) UpdatePassword(ctx context.Context, id string, hashedPassword string) error {
	query := `
		UPDATE "User"
		SET password = $1, "updatedAt" = now()
		WHERE id = $2
	`
	result, err := r.db.ExecContext(ctx, query, hashedPassword, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("user not found")
	}
	return nil
}

// Delete user
func (r *userRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM "User" WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("no rows deleted")
	}
	return nil
}

// FindByID
func (r *userRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	query := `SELECT * FROM "User" WHERE id = $1`
	var user model.User
	err := r.db.GetContext(ctx, &user, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByEmail
func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT * FROM "User" WHERE email = $1`
	var user model.User
	err := r.db.GetContext(ctx, &user, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByUsername
func (r *userRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT * FROM "User" WHERE username = $1`
	var user model.User
	err := r.db.GetContext(ctx, &user, query, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByIdentifier (email OR username)
func (r *userRepo) FindByIdentifier(ctx context.Context, identifier string) (*model.User, error) {
	query := `
		SELECT * FROM "User" 
		WHERE email = $1 OR username = $1
	`
	var user model.User
	err := r.db.GetContext(ctx, &user, query, identifier)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// OAuth Login → kalau user ada return, kalau nggak buat baru
func (r *userRepo) FindOrCreateOAuthUser(ctx context.Context, provider, providerID, email, name, image string) (*model.User, error) {
	// Coba cari user dulu
	user, err := r.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user != nil {
		return user, nil
	}

	// Kalau belum ada, insert baru
	query := `
		INSERT INTO "User" (name, email, username, role, country, image, "onboardingCompleted")
		VALUES ($1, $2, $3, 'user', 'Unknown', $4, false)
		RETURNING id, "createdAt", "updatedAt"
	`
	newUser := &model.User{
		Name:                &name,
		Email:               email,
		Username:            fmt.Sprintf("%s_%s", provider, providerID),
		Image:               &image,
		OnboardingCompleted: false,
	}

	err = r.db.QueryRowxContext(ctx, query, newUser.Name, newUser.Email, newUser.Username, newUser.Image).
		Scan(&newUser.ID, &newUser.CreatedAt, &newUser.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return newUser, nil
}

// FindAll + search + pagination
// repo/user_repo.go

func (r *userRepo) FindAll(ctx context.Context, search string, limit, offset int) ([]model.User, error) {
    // safety defaults
    if limit <= 0 {
        limit = 20
    }
    if offset < 0 {
        offset = 0
    }

    q := strings.Builder{}
    args := []interface{}{}
    q.WriteString(`SELECT * FROM "User"`)

    if strings.TrimSpace(search) != "" {
        // gunakan LOWER/ILIKE supaya case-insensitive
        q.WriteString(` WHERE name ILIKE $1 OR email ILIKE $1 OR username ILIKE $1`)
        args = append(args, "%"+search+"%")
        // now placeholders for LIMIT/OFFSET will be $2 and $3
        q.WriteString(` ORDER BY "createdAt" DESC LIMIT $2 OFFSET $3`)
        args = append(args, limit, offset)
    } else {
        q.WriteString(` ORDER BY "createdAt" DESC LIMIT $1 OFFSET $2`)
        args = append(args, limit, offset)
    }

    query := q.String()
    // debug logging (hapus atau gagalkan di prod)
	
    var users []model.User
    if err := r.db.SelectContext(ctx, &users, query, args...); err != nil {
		log.Printf("[DEBUG] FindAll error: %s query: %s args=%#v\n", err, query, args)
        return nil, err
    }
	fmt.Printf("[DEBUG] FindAll result: %d users\n", len(users))
    return users, nil
}

func (r *userRepo) Count(ctx context.Context, search string) (int, error) {
    q := strings.Builder{}
    args := []interface{}{}

    q.WriteString(`SELECT COUNT(*) FROM "User"`)
    if strings.TrimSpace(search) != "" {
        q.WriteString(` WHERE name ILIKE $1 OR email ILIKE $1 OR username ILIKE $1`)
        args = append(args, "%"+search+"%")
    }
    query := q.String()
    // log.Printf("[DEBUG] Count query: %s args=%#v\n", query, args)

    var total int
    if err := r.db.GetContext(ctx, &total, query, args...); err != nil {
        return 0, err
    }
    return total, nil
}
