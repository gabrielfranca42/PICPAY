// internal/infrastructure/client/http.go
package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ExternalServicesClient agrupa as implementações de chamadas de rede externas
type ExternalServicesClient struct {
	client    *http.Client
	authURL   string
	notifyURL string
}

// NewExternalServicesClient constrói o cliente injetando configurações de timeout rígidas
func NewExternalServicesClient(authURL, notifyURL string) *ExternalServicesClient {
	return &ExternalServicesClient{
		client: &http.Client{
			Timeout: 5 * time.Second, // Interrupção forçada da syscall após 5 segundos
		},
		authURL:   authURL,
		notifyURL: notifyURL,
	}
}

// Authorize executa chamada GET no mock autorizador
func (c *ExternalServicesClient) Authorize(ctx context.Context) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.authURL, nil)
	if err != nil {
		return false, fmt.Errorf("falha ao construir requisição de autorização: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("falha de conectividade com serviço autorizador: %w", err)
	}
	defer resp.Body.Close()

	// Descarte de memória residual no buffer para permitir reutilização de conexão TCP
	_, _ = io.Copy(io.Discard, resp.Body)

	// Validação de aderência ao contrato REST (Status 200/204)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return false, nil // Operação negada pelo autorizador
	}

	return true, nil
}

// Notify executa chamada POST no mock notificador
func (c *ExternalServicesClient) Notify(ctx context.Context, userID int64) error {
	// Payload estéril para satisfazer o verbo POST
	payload := []byte(`{}`)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.notifyURL, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("falha ao construir requisição de notificação: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("falha de conectividade com serviço notificador: %w", err)
	}
	defer resp.Body.Close()

	// O requisito dita que este serviço é instável. Lemos e descartamos o corpo.
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("serviço notificador retornou anomalia: HTTP %d", resp.StatusCode)
	}

	return nil
}