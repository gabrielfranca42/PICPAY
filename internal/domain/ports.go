// internal/domain/ports.go
package domain

import "context"

// Tx abstrai o comportamento de uma transação de banco de dados (ACID)
type Tx interface {
	Commit() error
	Rollback() error
}

// TransactionManager é o contrato para iniciar blocos transacionais
type TransactionManager interface {
	BeginTx(ctx context.Context) (Tx, error)
}

// UserRepository define o contrato para persistência e recuperação de Usuários
type UserRepository interface {
	// GetByIDWithLock recupera um usuário aplicando um bloqueio pessimista (FOR UPDATE)
	GetByIDWithLock(ctx context.Context, tx Tx, id int64) (*User, error)
	
	// UpdateBalance aplica a mutação de estado no saldo do usuário
	UpdateBalance(ctx context.Context, tx Tx, id int64, newBalance int64) error
}

// AuthorizationClient define o contrato para comunicação com o mock autorizador
type AuthorizationClient interface {
	Authorize(ctx context.Context) (bool, error)
}

// NotificationClient define o contrato para comunicação com o mock de notificação
type NotificationClient interface {
	Notify(ctx context.Context, userID int64) error
}