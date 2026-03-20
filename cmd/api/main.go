
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

)

func main() {
	// 1. Configuração de Log e Contexto de Sistema
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Interceptação de sinais do Sistema Operacional (SIGINT, SIGTERM) para Graceful Shutdown
	// Referência: https://pkg.go.dev/os/signal#NotifyContext
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Conexão com o Banco de Dados (Infraestrutura)
	dbConn, err := initializeDatabase()
	if err != nil {
		log.Fatalf("Erro crítico ao inicializar banco de dados: %v", err)
	}
	defer dbConn.Close()

	// 3. Injeção de Dependências (Composition Root)
	// A instanciação ocorre de baixo para cima: Infraestrutura -> Casos de Uso -> Apresentação

	/* Descomentar após a criação dos pacotes:
	
	// Repositórios e Clientes Externos (Adapters)
	userRepo := database.NewPostgresUserRepository(dbConn)
	txManager := database.NewPostgresTransactionManager(dbConn)
	authClient := client.NewHTTPAuthorizationClient("https://util.devi.tools/api/v2/authorize")
	notifyClient := client.NewHTTPNotificationClient("https://util.devi.tools/api/v1/notify")

	// Casos de Uso (Core/Domain)
	transferUseCase := usecase.NewTransferUseCase(userRepo, txManager, authClient, notifyClient)

	// Controladores HTTP (Handlers)
	transferHandler := handler.NewTransferHandler(transferUseCase)
	*/

	// 4. Configuração de Roteamento (HTTP ServeMux)
	// Utilizando as novas capacidades de roteamento do Go 1.22 (Method-based routing)
	// Referência: https://go.dev/blog/routing-enhancements
	mux := http.NewServeMux()

	// Mock do handler para fins de compilação inicial
	mux.HandleFunc("POST /transfer", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Endpoint configurado"}`))

	})

		// 5. Configuração do Servidor HTTP
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", serverPort),
		Handler: mux,
		// Prevenção de ataques Slowloris mitigando vazamento de conexões TCP
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 6. Execução Assíncrona do Servidor
	go func() {
		log.Printf("Servidor HTTP em execução na porta %s", serverPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Erro fatal no servidor HTTP: %v", err)
		}
	}()

	// 7. Bloqueio da Main Goroutine aguardando sinal do SO
	<-ctx.Done()
	log.Println("Sinal de desligamento recebido. Iniciando Graceful Shutdown...")

	// 8. Encerramento Gracioso (Graceful Shutdown)
	// Define um timeout de 10 segundos para finalizar as requisições HTTP em andamento (ex: transações longas).
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Falha durante o Graceful Shutdown: %v", err)
	}

	log.Println("Servidor encerrado com segurança.")
}

// initializeDatabase extrai a lógica de conexão e validação do SGBD
func initializeDatabase() (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	// sql.Open valida os argumentos, mas não estabelece a conexão TCP imediatamente
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("falha ao analisar DSN do banco de dados: %w", err)
	}

	// db.Ping força o estabelecimento da conexão TCP para validar credenciais e rede
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("falha ao conectar ao banco de dados (Ping): %w", err)
	}

	// Otimização do Pool de Conexões
	// Referência: https://go.dev/doc/database/manage-connections
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("Conexão com o banco de dados estabelecida com sucesso.")
	return db, nil
}