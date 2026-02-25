use event_sequencer::EventSequencer;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing::subscriber::set_global_default(
        tracing_subscriber::FmtSubscriber::builder()
            .with_max_level(tracing::Level::INFO)
            .finish(),
    )
    .expect("setting default subscriber failed");

    let sequencer = EventSequencer::new(1000); // 1000 event capacity
    
    tracing::info!("Event Sequencer starting on port 50053");
    
    // TODO: Add gRPC server setup
    tokio::signal::ctrl_c().await?;
    
    Ok(())
}
