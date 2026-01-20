use axum::{
    routing::post,
    Json, Router,
};
use serde::{Deserialize, Serialize};
use std::net::SocketAddr;
use tiktoken_rs::cl100k_base;

#[tokio::main]
async fn main() {
    let app = Router::new().route("/process", post(process_handler));
    let addr = SocketAddr::from(([0, 0, 0, 0], 3000));
    println!("Listening on {}", addr);
    axum::Server::bind(&addr)
        .serve(app.into_make_service())
        .await
        .unwrap();
}

#[derive(Deserialize)]
struct ProcessRequest {
    markdown: String,
}

#[derive(Serialize)]
struct ProcessResponse {
    chunks: Vec<String>,
    token_counts: Vec<usize>,
}

async fn process_handler(Json(payload): Json<ProcessRequest>) -> Json<ProcessResponse> {
    // 1. Sanitize (Simple Heuristics)
    let cleaned_text = sanitize_markdown(&payload.markdown);

    // 2. Chunk
    let chunks = semantic_chunking(&cleaned_text, 512, 50);

    let token_counts = chunks.iter()
        .map(|c| count_tokens(c))
        .collect();

    Json(ProcessResponse { chunks, token_counts })
}

/// Removes noise like footers, navs, and cookie banners based on keywords/density.
/// In a real implementation, this might parse the HTML if available, but for MD:
fn sanitize_markdown(raw: &str) -> String {
    raw.lines()
        .filter(|line| {
            let lower = line.to_lowercase();
            !lower.contains("copyright") && 
            !lower.contains("all rights reserved") && 
            !lower.contains("cookie policy") &&
            !lower.contains("[nav]") // Common in some MD converters
        })
        .collect::<Vec<&str>>()
        .join("\n")
}

/// Splits text into chunks of max_tokens with overlap.
/// Uses tiktoken for accurate BPE tokenization.
fn semantic_chunking(text: &str, max_tokens: usize, overlap: usize) -> Vec<String> {
    let bpe = cl100k_base().unwrap();
    let tokens = bpe.encode_with_special_tokens(text);
    
    if tokens.len() <= max_tokens {
        return vec![text.to_string()];
    }

    let mut chunks = Vec::new();
    let mut start_idx = 0;

    while start_idx < tokens.len() {
        let end_idx = std::cmp::min(start_idx + max_tokens, tokens.len());
        let chunk_tokens = &tokens[start_idx..end_idx];
        
        if let Ok(chunk_str) = bpe.decode(chunk_tokens.to_vec()) {
             chunks.push(chunk_str);
        }

        if end_idx == tokens.len() {
            break;
        }

        // Move forward by stride
        start_idx += max_tokens - overlap;
    }

    chunks
}

fn count_tokens(text: &str) -> usize {
    let bpe = cl100k_base().unwrap();
    bpe.encode_with_special_tokens(text).len()
}
