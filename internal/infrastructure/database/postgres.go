// internal/infrastructure/database/postgres.go
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/seu-usuario/picpay/internal/domain"
)

// postgresTx atua como um wrapper concreto para sql.Tx, implementando domain.Tx
type postgresTx struct {
	tx *sql.Tx
}

func (p *postgresTx) Commit() error   { return p.tx.Commit() }
func (p *postgresTx) Rollback() error { return p.tx.Rollback() }

// PostgresTransactionManager implementa o orquestrador de blocos ACID
type PostgresTransactionManager struct {
	db *sql.DB
}

func NewPostgresTransactionManager(db *sql.DB) *PostgresTransactionManager {
	return &PostgresTransactionManager{db: db}
}

func (m *PostgresTransactionManager) BeginTx(ctx context.Context) (domain.Tx, error) {
	// Inicia transação com nível de isolamento padrão do PostgreSQL (Read Committed)
	tx, err := m.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, err
	}
	return &postgresTx{tx: tx}, nil
}

// PostgresUserRepository implementa a persistência da entidade User
type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) GetByIDWithLock(ctx context.Context, tx domain.Tx, id int64) (*domain.User, error) {
	ptx, ok := tx.(*postgresTx)
	if !ok {
		return nil, errors.New("infraestrutura inválida: transação fornecida não pertence ao PostgreSQL")
	}

	query := `
		SELECT id, full_name, document, email, password, user_type, balance 
		FROM users 
		WHERE id = $1 
		FOR UPDATE
	`

	var user domain.User
	var userType string

	err := ptx.tx.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.FullName,
		&user.Document,
		&user.Email,
		&user.Password,
		&userType,
		&user.Balance,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("usuário não encontrado: %d", id)
		}
		return nil, fmt.Errorf("falha ao executar query: %w", err)
	}

	user.Type = domain.UserType(userType)
	return &user, nil
}

func (r *PostgresUserRepository) UpdateBalance(ctx context.Context, tx domain.Tx, id int64, newBalance int64) error {
	ptx, ok := tx.(*postgresTx)
	if !ok {
		return errors.New("infraestrutura inválida: transação fornecida não pertence ao PostgreSQL")
	}

	query := `UPDATE users SET balance = $1 WHERE id = $2`

	result, err := ptx.tx.ExecContext(ctx, query, newBalance, id)
	if err != nil {
		return fmt.Errorf("falha ao atualizar saldo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("falha ao verificar linhas afetadas: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("nenhuma linha afetada: usuário inexistente ou sem alteração de estado")
	}

	return nil
}