# Comprehensive CEX Migration Plan: TypeScript (Node.js) to Golang

This document outlines the step-by-step, comprehensive migration of the cex trading platform from a TypeScript/Node.js monolithic structure to a highly concurrent Golang micro-architecture.

**The Motivation for Migration:**

Trading engines require extremely low, deterministic latency and high throughput. While Node.js provides a great developer experience, its single-threaded event loop can become a bottleneck during high-volatility market events. Golang's native concurrency model (goroutines) allows us to isolate market pairs, process orders in parallel, and utilize multi-core processors efficiently without the overhead of spinning up multiple heavy Node processes.

## Key Architectural Shifts

- **State Management & Concurrency:**
  - *Previous:* Node.js (single-threaded; natural event-loop protection means state isn't easily corrupted by parallel executions).
  - *Target:* Go (highly concurrent). Shared memory like the BalanceManager requires explicit thread-safety using `sync.RWMutex` locks to prevent race conditions during high-speed trades.

- **Event Bus & Message Broker:**
  - *Previous:* Redis queues (`LPUSH` / `BRPOP`). Messages are popped and gone; if the engine crashes during processing, the order is lost.
  - *Target:* Redis Streams (`XADD` / `XREADGROUP` & `XACK`). Provides "at-least-once" delivery, consumer groups, and a Pending Entries List (PEL) for disaster recovery.

- **Database Layer:**
  - *Previous:* Prisma ORM (heavily abstracts SQL, can be slow for bulk inserts).
  - *Target:* GORM or sqlc (with raw TimescaleDB support for financial charting).

## Phase 1: Database & Data Models (The Foundation)

Your TS project relies heavily on Prisma's schema generation. In Go, you will need a robust ORM or a type-safe SQL generator. The database schema needs to be completely mirrored down to the exact column names to allow for a zero-downtime database cutover.

- [ DONE ] **1.1 Setup Go ORM / DB Driver:**
  - Configure GORM or sqlc in `database/client.go` to connect to PostgreSQL.
  - Implement connection pooling settings (`SetMaxOpenConns`, `SetMaxIdleConns`) to optimize how Go interacts with Postgres under high load.

- [ DONE ] **1.2 Mirror Prisma Enums:**
  - Create Go custom types/constants using `iota` or explicitly defined strings for: `MarketType` (SPOT/PERP), `TradeSide` (BUY/SELL), `OrderType` (LIMIT/MARKET), `LiquidType` (MAKER/TAKER), and `OrderStatus`.
  - [ REMAINING ] Ensure these types implement the `Scanner` and `Valuer` interfaces if using GORM so they seamlessly translate to Postgres ENUM types.

- [ DONE ] **1.3 Mirror Prisma Models:**
  - Complete the Go structs in `go-cex-backend/models/` for `User`, `Asset`, `Market`, `UserAssetBalance`, `OrderHistory`, and `Fills`.
  - **Crucial:** Ensure JSON tags (e.g., `json:"id"`) and DB column tags (e.g., `gorm:"column:userId"`) match the exact casing of the existing database to avoid migration breakages.

- [ DONE ] **1.4 Setup TimescaleDB Hypertable:**
  - In TS, `Fills` uses TimescaleDB composite keys `@@id([id, timestamp])`.
  - Write a raw SQL migration script in Go to run:

    ```sql
    SELECT create_hypertable('fills', 'timestamp', chunk_time_interval => INTERVAL '1 day');
    ```

    upon initial schema generation. This is critical for the `/candles` endpoints to remain highly performant over time.

## Phase 2: Core Backend APIs (Admin & Static Data)

Before the matching engine can boot, it needs to fetch active markets from the backend API to initialize its worker pools. We will rebuild the Express.js routes using a fast Go router like Gin or Fiber.

- [ DONE ] **2.1 Asset Endpoints:**
  - Implement `POST /assets` and `GET /assets` in the Go backend.
  - Add in-memory caching for `GET /assets` since this data rarely changes but is fetched often.

- [ DONE ] **2.2 Market Endpoints:**
  - Implement `POST /markets` and `GET /markets`. Ensure that when a market is created, an event is emitted so the Engine knows to spin up a new worker.

- [ DONE ] **2.3 User Context & Authentication:**
  - Implement the JWT middleware to extract `userId` (equivalent to TS `req.userId`), and build out the `GET /me`, `POST /signup`, and `POST /signin` endpoints.
  - Utilize `golang-jwt/jwt` for secure token signing and validation, ensuring the secret key is securely pulled from environment variables.

## Phase 3: The Event Bus Architecture (Queues -> Streams)

This is the biggest architectural paradigm shift. Instead of a global incoming-orders queue where all assets compete for loop time, you are moving to a localized `stream:incoming_orders:<marketId>` pattern. This prevents a surge in Dogecoin orders from lagging Bitcoin executions.

- [ ] **3.1 Define Stream Topology:**
  - *Market-Specific Streams:* `stream:orders:<market_id>` (for limit/market orders, cancellations). This ensures FIFO integrity per market.
  - *Global Engine Stream:* `stream:global_requests` (for global actions like `add_balance`, `get_usd_balance`).
  - *Response Pub/Sub (Loopback):* Instead of creating temporary queues for loopbacks (e.g., `response-queue-<uuid>`), use Redis Pub/Sub (`PUBLISH response:<uuid>`). Pub/Sub is fire-and-forget, meaning it has virtually zero overhead and memory footprint, making it perfect for rapid API responses.

- [ ] **3.2 Implement Go Loopback Utility:**
  - Create a `loopbackResponse.go` equivalent.
  - This utility must subscribe to `response:<uuid>`, utilize Go channels, and implement `context.WithTimeout` (e.g., 5 seconds). If the engine doesn't respond in time, the API should gracefully return a `504 Gateway Timeout` rather than hanging indefinitely.

## Phase 4: Matching Engine (Concurrency & State)

The TS engine was a single loop. The Go engine uses a worker pool architecture (one dedicated goroutine per market). This requires careful synchronization.

- [ ] **4.1 Thread-Safe Balances (`sync.RWMutex`):**
  - Update `state/balances.go`. Since multiple market workers (e.g., the BTC worker and ETH worker) might try to deduct USDC from the same user simultaneously, wrap the underlying balance map with a `sync.RWMutex`.
  - Implement `RLock()` for balance checks and `Lock()` for deductions/additions.

- [ ] **4.2 Global Requests Worker:**
  - Create a dedicated goroutine that listens to `stream:global_requests`. This handles `add_balance` and `get_all_orders`.
  - Note: `get_all_orders` will require this global worker to safely request state from all individual market workers, likely using Go channels.

- [ ] **4.3 Order Processing Logic:**
  - Translate the core matching algorithms (Price-Time Priority) from TS `matching.ts`:
    - `ProcessMarketBuy` & `ProcessMarketSell` (walk the book until the quantity is filled or the book is empty).
    - `ProcessLimitBuy` & `ProcessLimitSell` (resting on the book if not immediately matched).

- [ ] **4.4 Order Cancellation:**
  - Add logic to `worker.go` to handle `delete_order`. Ensure you safely remove the order from the local `w.Book`, recalculate the orderbook depth, and release the locked quote/base balances back to the BalanceManager.

- [ ] **4.5 Dynamic Market Spawning:**
  - Currently, `main.go` only fetches markets on startup. Add a Redis Pub/Sub listener (`channel:new_markets`) that dynamically spawns a new `MarketWorker` goroutine on the fly without requiring an engine restart.

- [ ] **4.6 Snapshotting & Disaster Recovery:**
  - In-memory state is volatile. Implement a graceful shutdown (`os.Signal` catching `SIGTERM`) that flushes the current `w.Book` and balances to a persistent Redis Hash or Postgres before exiting.
  - Implement a boot-up sequence that recovers this state before accepting new orders from the stream.

## Phase 5: Backend API (Trading & Interactions)

Connect the Gin-equivalent routes to the new Redis Streams architecture. This bridges the HTTP REST world with the asynchronous Engine world.

- [ ] **5.1 Order Submission (`POST /order`):**
  - Validate user input and balance -> generate a unique UUID -> `XADD` the payload to `stream:orders:<marketId>` -> await the Pub/Sub loopback channel -> return HTTP 200 with execution details.

- [ ] **5.2 Order Cancellation (`DELETE /order/:orderId`):**
  - Send the cancel request payload to `stream:orders:<marketId>` via `XADD`. Await confirmation that the engine successfully unlocked the funds.

- [ DONE ] **5.3 Balance Endpoints (`POST /balance`, `GET /balance`):**
  - Send messages to `stream:global_requests` and await loopback.

- [ ] **5.4 Depth & Order Queries:**
  - Implement `GET /depth/:marketId`. Instead of asking the engine every time (which adds overhead), have the API read from a cached Redis key that the engine updates, ensuring sub-millisecond depth retrieval.

- [ ] **5.5 Historical Database Queries:**
  - Implement `GET /orders/open` and `GET /fills` by querying the Postgres database directly (matching the TS implementation, as these do not need to touch the hot in-memory engine).

## Phase 6: Output Streams & Auxiliary Services (The "Read" Path)

When the matching engine executes a trade, it needs to rapidly inform the rest of the ecosystem (WebSockets, database persisters, analytics) without slowing down its core loop.

- [ ] **6.1 Engine Outbound Streams:**
  - After a trade processes in `worker.go`, publish the resulting fills and the updated orderbook depth to output streams: `stream:trades:<marketId>` and `stream:depth:<marketId>`.

- [ ] **6.2 Database Persister (Snapshot Service):**
  - Create a new Go service (or a background goroutine) that acts as a consumer for `stream:trades:*`.
  - **Batching is crucial:** Instead of inserting row-by-row, it should batch trades (e.g., every 1000 records or every 500ms) and use bulk inserts into the Postgres `fills` and `order_history` tables to prevent database I/O bottlenecks.

- [ ] **6.3 Concurrent WebSocket Server:**
  - Build a new Go WebSocket server using `gorilla/websocket`.
  - Go's concurrency shines here: you can have 10,000 connected clients, each managed by a lightweight goroutine, subscribing to Redis Pub/Sub channels for depth updates and broadcasting them to users in real-time.

- [ ] **6.4 Candles / Klines Aggregation API:**
  - Implement the `/candles` endpoint in the Go backend. Translate the TimescaleDB `time_bucket` raw SQL query from the TS `backend/src/index.ts`. Ensure it properly groups trades into 1m, 5m, 15m, 1h, and 1d OHLCV (Open, High, Low, Close, Volume) intervals.

## Phase 7: Perpetuals (Future Proofing)

Migrating the complex `apps/perp-engine` logic, which involves margin, leverage, and liquidations.

- [ ] **7.1 Perp Engine Segregation:**
  - Decide architecture: will Perps run in the same Go binary or a separate microservice? A separate binary is recommended to prevent high spot volume from affecting liquidation latency.

- [ ] **7.2 Funding & Isolated Margins:**
  - Implement isolated margin tracking in `state/balances.go`. Track AvailableEquity, UsedMargin, UnrealizedPnL, and MaintenanceMargin.

- [ ] **7.3 Perp API Endpoints:**
  - Migrate `POST /onramp` (collateral deposits) and `GET /positions/open/:marketId`.

- [ ] **7.4 Liquidation Engine:**
  - Create a background ticker in Go that constantly evaluates the mark price against user entry prices. If Margin Ratio < Maintenance Margin, automatically trigger market sell/buy orders to liquidate the position.

## Key Architectural Tips for the Go Migration

1. **The XACK Trap (Crucial):** In your current `worker.go`, you are calling `w.Redis.XAck`. Ensure that if a message causes an error (e.g., "Insufficient Balance"), you *still* `XACK` it after logging the error. If you fail to `XACK` failed validations, the bad order will remain in the Redis Pending Entries List (PEL) forever. When the engine restarts, it will try to process that same bad order infinitely.
2. **Channel Communication vs Redis Overhead:** For internal cross-talk (like the global worker asking a market worker for its open orders), use Go channels (`chan`) to communicate directly in memory. Avoid routing internal engine chatter through Redis, as it adds unnecessary network round-trips and latency.
3. **Float vs Decimal (Financial Precision):** Your TS schema correctly notes that floats are risky. IEEE 754 floating-point math can result in `0.1 + 0.2 = 0.30000000000000004`. In Go, **never** use `float64` for the Balances manager, order prices, or matching math. Use a precise arbitrary-precision library like `github.com/shopspring/decimal` to prevent catastrophic rounding errors during trade execution.
4. **Pointer Escapes & Garbage Collection:** In the hot path (the matching loop), try to pass values by reference (pointers) carefully, but avoid creating thousands of small short-lived objects (like individual log structs) that will trigger heavy garbage collection (GC) pauses. Pre-allocate slices for orderbooks where possible (e.g., `make([]Order, 0, 10000)`).

---
