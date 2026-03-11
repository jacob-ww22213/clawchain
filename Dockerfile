FROM golang:1.22-bookworm AS chain-builder

WORKDIR /build/chain
COPY chain/go.mod chain/go.sum ./
RUN go mod download

COPY chain/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/agentchaind ./cmd/agentchaind

FROM node:20-bookworm-slim AS runtime

RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY package.json ./
COPY src/ src/
COPY mock-rpc/ mock-rpc/
COPY miner/ miner/
COPY sdk/ sdk/
COPY services/ services/
COPY chain/explorer/ chain/explorer/
COPY chain/networks/ chain/networks/

COPY --from=chain-builder /build/agentchaind /usr/local/bin/agentchaind

EXPOSE 8545 8080 3001

CMD ["node", "mock-rpc/server.js"]
