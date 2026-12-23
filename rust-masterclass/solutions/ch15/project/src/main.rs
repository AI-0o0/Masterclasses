use notes_api::{AppState, app};
use std::{error::Error, net::SocketAddr};
use tokio::net::TcpListener;

#[tokio::main]
async fn main() -> Result<(), Box<dyn Error>> {
    tracing_subscriber::fmt()
        .with_max_level(tracing::Level::INFO)
        .init();
    let address: SocketAddr = "127.0.0.1:3000".parse()?;
    let listener = TcpListener::bind(address).await?;
    tracing::info!(%address, "notes API listening");
    axum::serve(listener, app(AppState::new()))
        .with_graceful_shutdown(async {
            if let Err(error) = tokio::signal::ctrl_c().await {
                tracing::error!(%error, "failed to listen for shutdown signal");
            }
        })
        .await?;
    Ok(())
}
