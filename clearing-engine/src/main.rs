use clearing_engine::ClearingEngine;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing::subscriber::set_global_default(
        tracing_subscriber::FmtSubscriber::builder()
            .with_max_level(tracing::Level::INFO)
            .finish(),
    )
    .expect("setting default subscriber failed");

    let engine = ClearingEngine::new(0.001); // 0.1% fee
    
    tracing::info!("Clearing Engine starting on port 50052");
    
    // TODO: Add gRPC server setup
    tokio::signal::ctrl_c().await?;
    
    Ok(())
}
