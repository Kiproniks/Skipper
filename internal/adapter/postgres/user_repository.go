package postgres

import (
	"context"
	"errors"
	"fmt"
	"skipper-backend/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool         *pgxpool.Pool
	files        *StoredFileRepository
	avatarBucket string
}

func NewUserRepository(pool *pgxpool.Pool, files *StoredFileRepository, avatarBucket string) *UserRepository {
	return &UserRepository{pool: pool, files: files, avatarBucket: avatarBucket}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	row := userToRow(*user)
	var pgErr *pgconn.PgError

	err := r.pool.
		QueryRow(
			ctx,
			`INSERT INTO users 
			(name, last_name, email, phone_number, password_hash, role)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id`,
			row.Name,
			row.LastName,
			row.Email,
			row.PhoneNumber,
			row.PasswordHash,
			row.Role,
		).
		Scan(&row.ID)
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrUserAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	user.ID = row.ID
	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var row userRow

	err := r.pool.
		QueryRow(
			ctx,
			`SELECT id, name, last_name, email, phone_number, password_hash, role, disabled_at
			FROM users 
			WHERE email = $1 AND disabled_at IS NULL`,
			email,
		).
		Scan(
			&row.ID,
			&row.Name,
			&row.LastName,
			&row.Email,
			&row.PhoneNumber,
			&row.PasswordHash,
			&row.Role,
			&row.DisabledAt,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	user := userToDomain(row)

	return &user, nil
}

func (r *UserRepository) GetByID(ctx context.Context, ID uint) (*domain.User, error) {
	var row userRow

	err := r.pool.
		QueryRow(
			ctx,
			`SELECT id, name, last_name, email, phone_number, password_hash, role, avatar_key, date_of_birth,
			       disabled_at, last_seen_at
			FROM users WHERE id = $1 AND disabled_at IS NULL`,
			ID,
		).
		Scan(
			&row.ID,
			&row.Name,
			&row.LastName,
			&row.Email,
			&row.PhoneNumber,
			&row.PasswordHash,
			&row.Role,
			&row.AvatarKey,
			&row.DateOfBirth,
			&row.DisabledAt,
			&row.LastSeenAt,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, classifyPostgresError(err)
	}

	user := userToDomain(row)

	return &user, nil
}

func (r *UserRepository) CheckUniquePhoneEmail(
	ctx context.Context,
	email string, phone *string) (
	map[string]bool, error,
) {
	args := []any{email}
	query := "SELECT email, phone_number FROM users WHERE email = $1"
	if phone != nil {
		query += " or phone_number = $2"
		args = append(args, phone)
	}

	rows, err := r.pool.
		Query(
			ctx,
			query,
			args...,
		)
	if err != nil {
		return nil, fmt.Errorf("check user email and phone: %w", err)
	}
	defer rows.Close()

	conflicts := map[string]bool{}

	for rows.Next() {
		var user userRow
		err := rows.Scan(&user.Email, &user.PhoneNumber)
		if err != nil {
			return nil, fmt.Errorf("scan email and phone from rows: %w", err)
		}
		if user.Email == email {
			conflicts["email"] = true
		}

		if phone != nil && user.PhoneNumber != nil && *user.PhoneNumber == *phone {
			conflicts["phone"] = true
		}
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("itreate email and phone from rows: %w", rows.Err())
	}

	return conflicts, nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, userID uint, expectedPasswordHash string) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin account deletion: %w", err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(rollbackCtx)
	}()

	var row userRow
	var avatarFileID *uint
	err = tx.QueryRow(
		ctx,
		`SELECT 
		id, password_hash, disabled_at, avatar_key, avatar_file_id
		FROM users 
		WHERE id = $1 FOR UPDATE`,
		userID,
	).
		Scan(
			&row.ID,
			&row.PasswordHash,
			&row.DisabledAt,
			&row.AvatarKey,
			&avatarFileID,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("lock user for account deletion: %w", err)
	}
	if row.DisabledAt != nil {
		return domain.ErrUnauthorized
	}
	if row.PasswordHash != expectedPasswordHash {
		return domain.ErrInvalidCurrentPassword
	}
	err = r.files.clearAvatar(ctx, tx, row.ID, r.avatarBucket, row.AvatarKey, avatarFileID)
	if err != nil {
		return fmt.Errorf("clear disabled user avatar: %w", err)
	}
	err = r.files.abortUserUploads(ctx, tx, row.ID)
	if err != nil {
		return fmt.Errorf("abort disabled user uploads: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE users 
		SET disabled_at = clock_timestamp() 
		WHERE id = $1`,
		row.ID,
	)
	if err != nil {
		return fmt.Errorf("disable user: %w", err)
	}
	_, err = tx.Exec(
		ctx,
		`DELETE FROM refresh_sessions 
		WHERE user_id = $1`,
		row.ID,
	)
	if err != nil {
		return fmt.Errorf("revoke disabled user sessions: %w", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit account deletion: %w", err)
	}
	return nil
}

func (r *UserRepository) UpdateUser(
	ctx context.Context,
	userID uint,
	changes domain.UserChanges,
) (*domain.User, error) {
	var updatedRow userRow
	err := r.pool.QueryRow(
		ctx,
		`UPDATE users SET
			name = COALESCE($2::text, name),
			last_name = COALESCE($3::text, last_name),
			email = COALESCE($4::text, email),
			role = COALESCE($5::text, role),
			password_hash = COALESCE($6::text, password_hash),
			phone_number = CASE WHEN $7::boolean THEN $8::text ELSE phone_number END,
			date_of_birth = COALESCE($9::date, date_of_birth)
		WHERE id = $1 AND disabled_at IS NULL
		RETURNING id, name, last_name, email, phone_number, password_hash, role, avatar_key, date_of_birth, disabled_at`,
		userID,
		changes.Name,
		changes.LastName,
		changes.Email,
		changes.Role,
		changes.PasswordHash,
		changes.PhoneProvided,
		changes.PhoneNumber,
		changes.DateOfBirth,
	).
		Scan(
			&updatedRow.ID,
			&updatedRow.Name,
			&updatedRow.LastName,
			&updatedRow.Email,
			&updatedRow.PhoneNumber,
			&updatedRow.PasswordHash,
			&updatedRow.Role,
			&updatedRow.AvatarKey,
			&updatedRow.DateOfBirth,
			&updatedRow.DisabledAt,
		)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "idx_users_email", "idx_users_phone_number":
			return nil, domain.ErrUserAlreadyExists
		}
	}
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}

	updatedUser := userToDomain(updatedRow)
	return &updatedUser, nil
}
