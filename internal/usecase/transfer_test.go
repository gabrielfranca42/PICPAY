// internal/usecase/transfer_test.go
package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/seu-usuario/picpay/internal/domain"
)

// --- MOCKS DE INFRAESTRUTURA ---

type mockRepo struct {
	getUserFunc    func(id int64) (*domain.User, error)
	updateBalFunc func(id int64, balance int64) error
}

func (m *mockRepo) GetByIDWithLock(ctx context.Context, tx domain.Tx, id int64) (*domain.User, error) {
	return m.getUserFunc(id)
}
func (m *mockRepo) UpdateBalance(ctx context.Context, tx domain.Tx, id int64, bal int64) error {
	return m.updateBalFunc(id, bal)
}

type mockTx struct{}
func (m *mockTx) Commit() error   { return nil }
func (m *mockTx) Rollback() error { return nil }

type mockTxManager struct {
	beginErr error
}
func (m *mockTxManager) BeginTx(ctx context.Context) (domain.Tx, error) {
	return &mockTx{}, m.beginErr
}

type mockAuth struct {
	authorized bool
	err        error
}
func (m *mockAuth) Authorize(ctx context.Context) (bool, error) {
	return m.authorized, m.err
}

type mockNotify struct{}
func (m *mockNotify) Notify(ctx context.Context, userID int64) error { return nil }

// --- SUITE DE TESTES ---

func TestTransferUseCase_Execute(t *testing.T) {
	ctx := context.Background()

	// Cenários de Teste
	tests := []struct {
		name          string
		payer         *domain.User
		payee         *domain.User
		transferValue int64
		authResult    bool
		wantErr       bool
		errMessage    string
	}{
		{
			name: "Sucesso: Transferência entre utilizadores comuns",
			payer: &domain.User{ID: 1, Type: domain.UserTypeCommon, Balance: 1000},
			payee: &domain.User{ID: 2, Type: domain.UserTypeCommon, Balance: 500},
			transferValue: 500,
			authResult:    true,
			wantErr:       false,
		},
		{
			name: "Erro: Saldo insuficiente",
			payer: &domain.User{ID: 1, Type: domain.UserTypeCommon, Balance: 100},
			payee: &domain.User{ID: 2, Type: domain.UserTypeCommon, Balance: 500},
			transferValue: 500,
			authResult:    true,
			wantErr:       true,
			errMessage:    "violação de política: saldo insuficiente",
		},
		{
			name: "Erro: Comerciante (Merchant) não pode enviar dinheiro",
			payer: &domain.User{ID: 1, Type: domain.UserTypeMerchant, Balance: 2000},
			payee: &domain.User{ID: 2, Type: domain.UserTypeCommon, Balance: 500},
			transferValue: 500,
			authResult:    true,
			wantErr:       true,
			errMessage:    "violação de política: lojistas não possuem permissão de envio",
		},
		{
			name: "Erro: Serviço de autorização externo nega a operação",
			payer: &domain.User{ID: 1, Type: domain.UserTypeCommon, Balance: 1000},
			payee: &domain.User{ID: 2, Type: domain.UserTypeCommon, Balance: 500},
			transferValue: 500,
			authResult:    false,
			wantErr:       true,
			errMessage:    "transferência recusada pelo serviço autorizador externo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Configuração dos Mocks para o cenário atual
			repo := &mockRepo{
				getUserFunc: func(id int64) (*domain.User, error) {
					if id == tt.payer.ID { return tt.payer, nil }
					if id == tt.payee.ID { return tt.payee, nil }
					return nil, errors.New("not found")
				},
				updateBalFunc: func(id int64, bal int64) error { return nil },
			}
			
			auth := &mockAuth{authorized: tt.authResult}
			txManager := &mockTxManager{}
			notify := &mockNotify{}

			// Instanciação do UseCase
			uc := NewTransferUseCase(repo, txManager, auth, notify)

			// Execução
			err := uc.Execute(ctx, tt.payer.ID, tt.payee.ID, tt.transferValue)

			// Validação de Resultados
			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err.Error() != tt.errMessage {
				t.Errorf("Execute() error message = %q, want %q", err.Error(), tt.errMessage)
			}
		})
	}
}