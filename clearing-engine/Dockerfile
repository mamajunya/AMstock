# Build stage
FROM rust:1.83 as builder

WORKDIR /app

# Copy manifests
COPY Cargo.toml Cargo.lock ./
COPY exchange-engine/Cargo.toml ./exchange-engine/
COPY clearing-engine/Cargo.toml ./clearing-engine/
COPY event-sequencer/Cargo.toml ./event-sequencer/

# Create placeholder lib.rs for workspace members
RUN mkdir -p exchange-engine/src event-sequencer/src && \
    echo "fn main() {}" > exchange-engine/src/lib.rs && \
    echo "fn main() {}" > event-sequencer/src/lib.rs

# Copy source code
COPY clearing-engine/src ./clearing-engine/src

# Build for release
RUN cargo build --release --package clearing-engine

# Runtime stage
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/target/release/clearing-engine /app/clearing-engine

EXPOSE 50052

CMD ["/app/clearing-engine"]
