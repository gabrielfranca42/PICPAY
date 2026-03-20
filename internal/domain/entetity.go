// internal/domain/entity.go
package domain

import "time"

// UserType restringe os tipos de usuários permitidos no sistema
type UserType string

const (
	UserTypeCommon   UserType = "COMMON"
	UserTypeMerchant UserType = "MERCHANT"
)

// User representa a entidade central do usuário no sistema
type User struct {
	ID       int64
	FullName string
	Document string // CPF ou CNPJ (Único)
	Email    string // Único
	Password string
	Type     UserType
	Balance  int64 // Representado em centavos (ex: R$ 10,00 = 1000)
}

// Transaction representa o registro de uma transferência efetuada
type Transaction struct {
	ID        int64
	PayerID   int64
	PayeeID   int64
	Value     int64
	CreatedAt time.Time
}