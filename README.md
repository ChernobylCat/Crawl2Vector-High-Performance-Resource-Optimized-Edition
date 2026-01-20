# Crawl2Vector Core

> **High-Performance Ingestion Engine** - Resource-optimized crawling pipeline built with Rust.

---

A high-performance, memory-safe crawling and ingestion engine designed for limited resource environments. It utilizes Rust's ownership model and Semaphore pattern for safe concurrency.

## ⚡ Features

- **Memory Safe**: Zero-cost abstractions and safe concurrency.
- **Resource Optimized**: Bounded resource usage using Semaphores.
- **High Concurrency**: Efficient async runtime (Tokio).

## 🛠 Tech Stack

- **Rust**: Core logic implementation.
- **Tokio**: Asynchronous runtime.
- **Docker**: Deployment containerization.

## 🚀 Usage

```bash
# Run the orchestrator
cd orchestrator
cargo run --release
```

## 📄 License
MIT
