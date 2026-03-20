package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	permify_client "github.com/permify/permify-go/pkg/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"taiga-back/pkg/gitops"
)

func main() {
	var (
		repoURL           string
		branch            string
		policyFilePattern string
		permifyGRPCAddr   string
		pollingInterval   time.Duration
		repoLocalPath     string
	)

	flag.StringVar(&repoURL, "repo-url", "", "URL of the Git repository containing policy files")
	flag.StringVar(&branch, "branch", "main", "Branch to monitor for policy changes")
	flag.StringVar(&policyFilePattern, "policy-file-pattern", "*.perm", "Glob pattern for policy files (e.g., *.perm, policies/*.yaml)")
	flag.StringVar(&permifyGRPCAddr, "permify-grpc-address", "localhost:6567", "Address of the Permify gRPC server")
	flag.DurationVar(&pollingInterval, "polling-interval", 5*time.Minute, "Interval to check for new policy changes (e.g., 60s, 5m)")
	flag.StringVar(&repoLocalPath, "repo-local-path", "permify-policies", "Local path to clone the Git repository")

	flag.Parse()

	if repoURL == "" {
		log.Fatal("Error: --repo-url is required")
	}

	log.Printf("Starting Permify GitOps Syncer with settings:")
	log.Printf("  Repo URL: %s", repoURL)
	log.Printf("  Branch: %s", branch)
	log.Printf("  Policy File Pattern: %s", policyFilePattern)
	log.Printf("  Permify gRPC Address: %s", permifyGRPCAddr)
	log.Printf("  Polling Interval: %s", pollingInterval)
	log.Printf("  Repo Local Path: %s", repoLocalPath)

	// --- Initialize Permify gRPC Client ---
	conn, err := grpc.Dial(permifyGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to Permify gRPC server at %s: %v", permifyGRPCAddr, err)
	}
	defer conn.Close()

	// Initialize the Permify Go Client
	// Note: The permify-go client library often wraps gRPC connections.
	// You might need to adjust this initialization based on its specific API.
	permifyClient, err := permify_client.NewClient(permify_client.WithGRPCDialOptions(permify_client.WithGRPCConnection(conn)))
	if err != nil {
		log.Fatalf("Failed to create Permify client: %v", err)
	}
	defer permifyClient.Close()

	// --- Initialize GitOps Syncer ---
	syncer, err := gitops.NewSyncer(permifyClient, repoLocalPath, repoURL, branch, policyFilePattern)
	if err != nil {
		log.Fatalf("Failed to create GitOps Syncer: %v", err)
	}

	// --- Setup context for graceful shutdown ---
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- Run initial sync immediately ---
	log.Println("Performing initial policy sync...")
	if err := syncer.SyncPolicies(ctx); err != nil {
		log.Printf("Initial policy sync failed: %v", err)
	} else {
		log.Println("Initial policy sync completed successfully.")
	}

	// --- Start periodic synchronization ---
	ticker := time.NewTicker(pollingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("Performing scheduled policy sync...")
			if err := syncer.SyncPolicies(ctx); err != nil {
				log.Printf("Scheduled policy sync failed: %v", err)
			} else {
				log.Println("Scheduled policy sync completed successfully.")
			}
		case <-ctx.Done():
			log.Println("Shutting down Permify GitOps Syncer...")
			return
		}
	}
}