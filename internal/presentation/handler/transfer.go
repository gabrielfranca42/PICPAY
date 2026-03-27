// internal/presentation/handler/transfer.go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/seu-usuario/picpay/internal/usecase"
)

// TransferRequest mapeia o contrato JSON de entrada exigido pelo desafio
type TransferRequest struct {
	Value float64 `json:"value"`
	Payer int64   `json:"payer"`
	Payee int64   `json:"payee"`
}

// TransferHandler encapsula as dependências para rotas de transferência
type TransferHandler struct {
	transferUseCase *usecase.TransferUseCase
}

func NewTransferHandler(uc *usecase.TransferUseCase) *TransferHandler {
	return &TransferHandler{transferUseCase: uc}
}

// Handle é o método principal que processa a requisição POST /transfer
func (h *TransferHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// Restrição de verbo HTTP
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}

	// Proteção contra payload excessivo (1MB max)
	r.Body = http.MaxBytesReader(w, r.Body, 1048576)

	// Decodificação JSON Estrita
	var req TransferRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // Rejeita campos desconhecidos no JSON

	if err := dec.Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "formato JSON inválido ou campos ausentes")
		return
	}

	// Validações de entrada primárias
	if req.Value <= 0 {
		respondWithError(w, http.StatusUnprocessableEntity, "valor deve ser maior que zero")
		return
	}
	if req.Payer == 0 || req.Payee == 0 {
		respondWithError(w, http.StatusUnprocessableEntity, "identificadores de pagador e recebedor são obrigatórios")
		return
	}

	// Conversão de Float para Inteiro (Centavos) para proteção de precisão monetária
	valueInCents := int64(req.Value * 100)

	// Invocação do Caso de Uso (Domínio)
	err := h.transferUseCase.Execute(r.Context(), req.Payer, req.Payee, valueInCents)
	if err != nil {
		// Em um ambiente de produção real, o erro deveria ser avaliado (errors.Is/errors.As)
		// para mapear falhas de negócio (422) vs falhas de servidor (500).
		respondWithError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	// Resposta de Sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // O desafio não especifica 201 Created para transferência, 200 OK é o padrão RESTful para processamento síncrono.
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": "transferência realizada com sucesso",
	})
}

// respondWithError é uma função utilitária para padronizar respostas de falha RESTful
func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}