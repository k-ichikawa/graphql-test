package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

type Resolver struct {
	DB *sql.DB
}

// NewUser は新しいユーザーを作成する
func (r *Resolver) NewUser(ctx context.Context, name string, email string) (*User, error) {
	stmt, err := r.DB.Prepare("INSERT INTO users(id, name, email) VALUES(?, ?, ?)")
	if err != nil {
		return nil, fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	id := uuid.New().String()
	_, err = stmt.Exec(id, name, email)
	if err != nil {
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}

	return &User{
		ID:    id,
		Name:  name,
		Email: email,
	}, nil
}

// Usersはすべてのユーザーを取得する
func (r *Resolver) Users(ctx context.Context) ([]*User, error) {
	rows, err := r.DB.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &u)
	}

	return users, nil
}

// UserByIDは特定のユーザーをIDで取得する
func (r *Resolver) UserByID(ctx context.Context, id string) (*User, error) {
	row := r.DB.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id)

	var u User
	if err := row.Scan(&u.ID, &u.Name, &u.Email); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // ユーザーが見つからない場合はnilを返す
		}
		return nil, fmt.Errorf("failed to scan user: %w", err)
	}

	return &u, nil
}

// UpdateUserはユーザーの情報を更新する
func (r *Resolver) UpdateUser(ctx context.Context, id string, name *string, email *string) (*User, error) {
	// 現在のユーザー情報を取得
	var u User
	row := r.DB.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id)
	if err := row.Scan(&u.ID, &u.Name, &u.Email); err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if name != nil {
		u.Name = *name
	}
	if email != nil {
		u.Email = *email
	}

	// ユーザー情報を更新
	_, err := r.DB.Exec("UPDATE users SET name = ?, email = ? WHERE id = ?", u.Name, u.Email, u.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return &u, nil
}

// DeleteUserはユーザーを削除する
func (r *Resolver) DeleteUser(ctx context.Context, id string) (*bool, error) {
	result, err := r.DB.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return nil, fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to get rows affected: %w", err)
	}

	deleted := rowsAffected > 0
	return &deleted, nil
}

// Implementing the ResolverRoot interface
func (r *Resolver) Mutation() MutationResolver {
	return r
}

func (r *Resolver) Query() QueryResolver {
	return r
}
