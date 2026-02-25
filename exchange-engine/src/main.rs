use exchange_engine::MatchingEngine;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing::subscriber::set_global_default(
        tracing_subscriber::FmtSubscriber::builder()
            .with_max_level(tracing::Level::INFO)
            .finish(),
    )
    .expect("setting default subscriber failed");

    let redis_url = std::env::var("REDIS_URL")
        .unwrap_or_else(|_| "redis://localhost".to_string());
    
    tracing::info!("Exchange Engine starting on port 50051");
    tracing::info!("Using Redis at {}", redis_url);
    
    // Create matching engine
    let _engine = MatchingEngine::new(redis_url);
    
    // TODO: Add gRPC server setup
    tokio::signal::ctrl_c().await?;
    
    Ok(())
}
