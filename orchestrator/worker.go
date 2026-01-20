package worker

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
	"golang.org/x/sync/semaphore"
)

// Config holds the worker configuration
type Config struct {
	MaxConcurrentBrowsers int64
	FirecrawlTimeout      time.Duration
}

// JobProcessor handles the processing of crawling jobs
type JobProcessor struct {
	sem       *semaphore.Weighted
	config    Config
	firecrawl FirecrawlClient // A defined interface for the Firecrawl service
	rustProc  RustClient      // A defined interface for the Rust sidecar
}

// NewJobProcessor creates a new processor with a hard semaphore limit
func NewJobProcessor(cfg Config, fc FirecrawlClient, rp RustClient) *JobProcessor {
	return &JobProcessor{
		sem:       semaphore.NewWeighted(cfg.MaxConcurrentBrowsers),
		config:    cfg,
		firecrawl: fc,
		rustProc:  rp,
	}
}

// ProcessTask is the asynq handler
func (p *JobProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	// Parse payload (simplified)
	url := string(t.Payload())
	log.Printf("Received task for URL: %s", url)

	// 1. ACQUIRE SEMAPHORE
	// This blocks until a slot is available (max 20). 
	// Asynq will handle the waiting/retrying logic if this times out, 
	// but here we just block to ensure we never overwhelm the RAM.
	// We use the context from asynq to allow cancellation.
	if err := p.sem.Acquire(ctx, 1); err != nil {
		log.Printf("Failed to acquire semaphore: %v", err)
		return err
	}
	defer p.sem.Release(1)

	// 2. CRAWL (With Strict Timeout)
	// We create a separate context for the actual crawl operation to ensure
	// we kill the request (and hopefully the browser) if it hangs.
	crawlCtx, cancel := context.WithTimeout(ctx, p.config.FirecrawlTimeout)
	defer cancel()

	log.Printf("Starting crawl for %s...", url)
	rawMarkdown, err := p.firecrawl.Scrape(crawlCtx, url)
	if err != nil {
		log.Printf("Crawl failed: %v", err)
		return fmt.Errorf("crawling failed: %w", err)
	}

	// 3. PROCESS (Rust Sidecar)
	// CPU-bound, but generally fast. We don't strictly semaphore this 
	// as it uses much less RAM than Chrome, but we could if needed.
	log.Printf("Processing markdown for %s...", url)
	vectors, err := p.rustProc.Process(ctx, rawMarkdown)
	if err != nil {
		return fmt.Errorf("processing failed: %w", err)
	}

	// 4. DONE
	log.Printf("Successfully processed %s. Generated %d chunks.", url, len(vectors))
	return nil
}

// --- Interfaces for context ---

type FirecrawlClient interface {
	Scrape(ctx context.Context, url string) (string, error)
}

type RustClient interface {
	Process(ctx context.Context, markdown string) ([]string, error)
}
