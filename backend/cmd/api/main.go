package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/AmirulJusticia0507/jogjakia/backend/internal/api"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/auth"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/clinical"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/verification"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var pool *pgxpool.Pool
	var asnVerifier, nonASNVerifier *auth.OIDCVerifier
	var verificationService *verification.Service
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		var err error
		pool, err = pgxpool.New(context.Background(), databaseURL)
		if err != nil {
			log.Fatalf("configure database: %v", err)
		}
		defer pool.Close()
		documentDirectory := os.Getenv("KTP_STORAGE_DIR")
		if documentDirectory == "" {
			documentDirectory = "var/ktp"
		}
		documentStore, err := verification.NewLocalStore(documentDirectory)
		if err != nil {
			log.Printf("verification document store unavailable; verification endpoints disabled: %v", err)
		} else {
			verificationService = &verification.Service{Pool: pool, Store: documentStore}
		}
		issuer := os.Getenv("SSO_REALM_URL")
		if issuer == "" {
			issuer = "https://sso.jogjaprov.go.id/realms/satriya"
		}
		clientID := os.Getenv("SSO_CLIENT_ID")
		if clientID == "" {
			clientID = "diy-gov"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		asnVerifier, err = auth.NewOIDCVerifier(ctx, issuer, clientID)
		cancel()
		if err != nil {
			log.Printf("SSO verifier unavailable; authentication endpoints disabled: %v", err)
		}
		nonASNRealm := os.Getenv("NON_ASN_SSO_REALM_URL")
		nonASNClientID := os.Getenv("NON_ASN_SSO_CLIENT_ID")
		if nonASNRealm != "" && nonASNClientID != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			nonASNVerifier, err = auth.NewOIDCVerifier(ctx, nonASNRealm, nonASNClientID)
			cancel()
			if err != nil {
				log.Printf("non-ASN OIDC verifier unavailable; non-ASN login disabled: %v", err)
			}
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"status":"ok"}`)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if pool == nil {
			writeJSON(w, http.StatusServiceUnavailable, `{"status":"not_ready","reason":"database_not_configured"}`)
			return
		}
		if asnVerifier == nil {
			writeJSON(w, http.StatusServiceUnavailable, `{"status":"not_ready","reason":"identity_provider_unavailable"}`)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, `{"status":"not_ready","reason":"database_unavailable"}`)
			return
		}
		writeJSON(w, http.StatusOK, `{"status":"ready"}`)
	})
	(&api.Handlers{Pool: pool, ASNVerifier: asnVerifier, NonASNVerifier: nonASNVerifier, Verification: verificationService}).Register(mux)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if pool != nil {
		go clinical.RunEpisodeCloser(ctx, pool, time.Hour, func(err error) {
			log.Printf("clinical episode closer: %v", err)
		})
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown: %v", err)
		}
	}()

	log.Printf("JogjaKIA API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
