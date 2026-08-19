// judge-worker: pure AMQP consumer — no HTTP server.
// Dequeues JudgeTasks, runs them in Judge0, persists verdicts, publishes Redis events.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/ai-online-judge/judge-worker/internal/config"
	"github.com/ai-online-judge/judge-worker/internal/consumer"
	"github.com/ai-online-judge/judge-worker/internal/repository"
	"github.com/ai-online-judge/judge-worker/internal/service"
	"github.com/ai-online-judge/pkg/database"
)

func main() {
	// ── Step 1: Load Configuration ──────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[judge-worker] Config error: %v", err)
	}

	// ── Step 2: Establish External Connections ───────────────────────────────────

	// Context for graceful shutdown — cancelled on SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()


	// PostgreSQL — stores verdict and effort_based_metrics after every execution
	db, err := database.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("[judge-worker] PostgreSQL connection failed: %v", err)
	}
	defer db.Close()
	log.Println("[judge-worker] PostgreSQL connected")

	// Redis — Pub/Sub channel for real-time verdict delivery to websocket-service
	rdb, err := database.NewRedisClient()
	if err != nil {
		log.Fatalf("[judge-worker] Redis connection failed: %v", err)
	}
	defer rdb.Close()
	log.Println("[judge-worker] Redis connected")

	// RabbitMQ — dequeue JudgeTasks published by the API Gateway
	amqpConn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("[judge-worker] RabbitMQ connection failed: %v", err)
	}
	defer amqpConn.Close()

	amqpCh, err := amqpConn.Channel()
	if err != nil {
		log.Fatalf("[judge-worker] RabbitMQ channel failed: %v", err)
	}
	defer amqpCh.Close()
	log.Println("[judge-worker] RabbitMQ connected")

	submissionRepo := repository.NewSubmissionRepository(db)
	tcRepo := repository.NewTestCaseRepository(db)
	leaderboardRepo := repository.NewLeaderboardRepository(rdb)

	judgeSvc := service.NewJudgeService(submissionRepo, tcRepo, leaderboardRepo, cfg.Judge0URL, cfg.ASTServiceURL, rdb)
	amqpConsumer := consumer.NewAMQPConsumer(amqpCh, judgeSvc)

	log.Println("[judge-worker] Starting Executor — waiting for judge tasks on queue: judge.tasks")
	if err := amqpConsumer.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("[judge-worker] Consumer exited with error: %v", err)
	}
	log.Println("[judge-worker] Graceful shutdown complete")
}
