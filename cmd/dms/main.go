package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tcwitte/dms/internal/dms"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if len(os.Args) > 1 && os.Args[1] == "prune" {
		if err := prune(logger); err != nil {
			logger.Error("prune failed", "error", err)
			os.Exit(1)
		}
		return
	}
	if err := run(logger); err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	issuer, audience := os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_AUDIENCE")
	if issuer == "" || audience == "" {
		return errors.New("OIDC_ISSUER and OIDC_AUDIENCE are required")
	}
	maxUpload, err := envInt64("MAX_UPLOAD_BYTES", 32<<20)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mongoURI := env("MONGO_URI", "mongodb://localhost:27017")
	mongoDB := env("MONGO_DATABASE", "dms")
	mclient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return err
	}
	defer mclient.Disconnect(context.Background())
	if err = mclient.Ping(ctx, nil); err != nil {
		return err
	}
	repo := dms.NewMongoRepository(mclient, mongoDB)
	if err = repo.EnsureIndexes(ctx); err != nil {
		return err
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	endpoint := os.Getenv("S3_ENDPOINT")
	s3opts := []func(*s3.Options){func(o *s3.Options) { o.UsePathStyle = true }}
	if endpoint != "" {
		s3opts = append(s3opts, func(o *s3.Options) { o.BaseEndpoint = aws.String(endpoint) })
	}
	s3client := s3.NewFromConfig(awsCfg, s3opts...)
	blobs := dms.NewS3BlobStore(s3client, env("S3_BUCKET", "dms"))
	service := &dms.Service{Repo: repo, Blobs: blobs, Logger: logger}

	auth, err := dms.OIDCAuth(ctx, issuer, audience)
	if err != nil {
		return err
	}
	api := &dms.API{Service: service, Logger: logger, MaxUpload: maxUpload}
	server := &http.Server{Addr: env("HTTP_ADDR", ":8080"), Handler: api.Handler(auth), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	logger.Info("HTTP server listening", "address", server.Addr)
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func prune(logger *slog.Logger) error {
	ctx := context.Background()
	mclient, err := mongo.Connect(ctx, options.Client().ApplyURI(env("MONGO_URI", "mongodb://localhost:27017")))
	if err != nil {
		return err
	}
	defer mclient.Disconnect(ctx)
	if err = mclient.Ping(ctx, nil); err != nil {
		return err
	}
	repo := dms.NewMongoRepository(mclient, env("MONGO_DATABASE", "dms"))
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	endpoint := os.Getenv("S3_ENDPOINT")
	s3opts := []func(*s3.Options){func(o *s3.Options) { o.UsePathStyle = true }}
	if endpoint != "" {
		s3opts = append(s3opts, func(o *s3.Options) { o.BaseEndpoint = aws.String(endpoint) })
	}
	service := &dms.Service{Repo: repo, Blobs: dms.NewS3BlobStore(s3.NewFromConfig(awsCfg, s3opts...), env("S3_BUCKET", "dms")), Logger: logger}
	if err = service.Prune(); err != nil {
		return err
	}
	logger.Info("prune completed")
	return nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func envInt64(key string, fallback int64) (int64, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, e := strconv.ParseInt(v, 10, 64)
	if e != nil || n < 1 {
		return 0, fmt.Errorf("invalid %s: must be a positive integer", key)
	}
	return n, nil
}
