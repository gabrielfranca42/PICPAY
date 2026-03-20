// internal/usecase/transfer.go
package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/seu-usuario/picpay/internal/domain"
)

// TransferUseCase orquestra o fluxo de transferência bancária
type TransferUseCase struct {
	repo         domain.UserRepository
	txManager    domain.TransactionManager
	authClient   domain.AuthorizationClient
	notifyClient domain.NotificationClient
}

// NewTransferUseCase injeta as dependências necessárias baseadas nas interfaces de domínio
func NewTransferUseCase(
	r domain.UserRepository,
	tx domain.TransactionManager,
	a domain.AuthorizationClient,
	n domain.NotificationClient,
) *TransferUseCase {
	return &TransferUseCase{
		repo:         r,
		txManager:    tx,
		authClient:   a,
		notifyClient: n,
	}
}

// Execute contém o algoritmo transacional da transferência
func (uc *TransferUseCase) Execute(ctx context.Context, payerID, payeeID int64, value int64) error {
	// 1. Validação de pré-condições
	if value <= 0 {
		return errors.New("valor de transferência deve ser maior que zero")
	}
	if payerID == payeeID {
		return errors.New("operação não permitida: pagador e recebedor idênticos")
	}

	// 2. Chamada de Rede Síncrona: Autorização
	authorized, err := uc.authClient.Authorize(ctx)
	if err != nil || !authorized {
		return errors.New("transferência recusada pelo serviço autorizador externo")
	}

	// 3. Início de bloco ACID
	tx, err := uc.txManager.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("falha de infraestrutura ao iniciar transação: %w", err)
	}
	
	// Prevenção de deadlock/leak de transação. O Rollback() é ignorado se Commit() ocorrer com sucesso.
	defer func() {
		_ = tx.Rollback()
	}()

	// 4. Aquisição de Lock Pessimista - Pagador
	payer, err := uc.repo.GetByIDWithLock(ctx, tx, payerID)
	if err != nil {
		return fmt.Errorf("falha ao processar pagador: %w", err)
	}

	// Validações de regra de negócio do Pagador
	if payer.Type != domain.UserTypeCommon {
		return errors.New("violação de política: lojistas não possuem permissão de envio")
	}
	if payer.Balance < value {
		return errors.New("violação de política: saldo insuficiente")
	}

	// 5. Aquisição de Lock Pessimista - Recebedor
	payee, err := uc.repo.GetByIDWithLock(ctx, tx, payeeID)
	if err != nil {
		return fmt.Errorf("falha ao processar recebedor: %w", err)
	}

	// 6. Mutação de Estado
	if err := uc.repo.UpdateBalance(ctx, tx, payer.ID, payer.Balance-value); err != nil {
		return fmt.Errorf("falha na mutação do pagador: %w", err)
	}
	if err := uc.repo.UpdateBalance(ctx, tx, payee.ID, payee.Balance+value); err != nil {
		return fmt.Errorf("falha na mutação do recebedor: %w", err)
	}

	// 7. Efetivação das operações no SGBD
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("falha ao submeter transação: %w", err)
	}

	// 8. Mensageria Assíncrona: Serviço de Notificação Instável
	// O contexto é desvinculado da requisição HTTP original para evitar o cancelamento
	// da notificação caso o cliente HTTP interrompa a conexão (Client Disconnect).
	go func(payeeID int64) {
		bgCtx := context.Background()
		if err := uc.notifyClient.Notify(bgCtx, payeeID); err != nil {
			log.Printf("[DEAD-LETTER] falha ao notificar recebedor %d: %v\n", payeeID, err)
		}
	}(payee.ID)

	return nil
}