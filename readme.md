# Betfair API Wrapper (Go)

A lightweight Go service that provides a proxy layer to the Betfair Exchange API. This service handles both REST and streaming connections to Betfair and must be deployed in Australia (or through an Australian proxy) to comply with Betfair's geographic restrictions.

## Purpose

This service acts as a geographic proxy for the main trading platform, enabling:
- ✅ Betfair REST API access from restricted regions
- ✅ Betfair streaming API connections
- ✅ Session management and authentication
- ✅ Request/response logging and monitoring

## Architecture

```
Trading Platform (EU) → Betfair Wrapper (AU) → Betfair Exchange (UK)
```

The wrapper exposes a clean HTTP API that mirrors Betfair's functionality while handling the complexity of authentication, session management, and geographic requirements.

## Prerequisites

- Go 1.21+
- Betfair account with API access
- App key from Betfair Developer Program
- Valid session token or certificate-based authentication

## Configuration

Create a `.env` file in the root directory:

```env
# Betfair Credentials
BETFAIR_APP_KEY=your_app_key_here
BETFAIR_USERNAME=your_username
BETFAIR_PASSWORD=your_password
BETFAIR_KEY_BASE64=Base64 encoded key
BETFAIR_CERT_BASE64=Base64 encoded cert

# Server Configuration
PORT=8080

# Turso logging - update for your desired logging
TURSO_URL=xxx
TURSO_KEY=xxx
```

## Installation

```bash
# Clone and navigate to service
cd services/betfair-api-wrapper-go

# Install dependencies
go mod download

# Build
go build -o bin/betfair-wrapper ./main.go
```

## Running Locally

```bash
# Run directly
go run main.go

# Or use the binary
./bin/betfair-wrapper
```

## API Endpoints

### REST API

#### Event Types
```
GET /api/rest/event-types
```
List all available event types (e.g., Soccer, Tennis, Horse Racing).

**Response:** Array of event types with IDs and names.

---

#### Competitions
```
GET /api/rest/competitions?eventTypeIds=1,2&countryCodes=GB,AU
```
List competitions filtered by event types and/or country codes.

**Query Parameters:**
- `eventTypeIds` (optional): Comma-separated event type IDs
- `countryCodes` (optional): Comma-separated ISO country codes

**Response:** Array of competition objects.

---

#### Countries
```
GET /api/rest/countries
```
List all countries with active markets.

**Response:** Array of country codes and names.

---

#### Events
```
GET /api/rest/events?competitionIds=1,2&textQuery=match
```
List events filtered by competitions and/or text search.

**Query Parameters:**
- `competitionIds` (optional): Comma-separated competition IDs
- `textQuery` (optional): Search term for event names

**Response:** Array of event objects.

---

#### Market Types
```
GET /api/rest/market-types?eventTypeIds=1,2&textQuery=match
```
List available market types (e.g., MATCH_ODDS, OVER_UNDER_25).

**Query Parameters:**
- `eventTypeIds` (optional): Comma-separated event type IDs
- `textQuery` (optional): Search term for market type names

**Response:** Array of market type names.

---

#### Market Catalogues
```
GET /api/rest/market-catalogues?eventIds=1,2&marketTypeIds=MATCH_ODDS
```
Retrieve detailed market information including runners and metadata.

**Query Parameters:**
- `eventIds` (optional): Comma-separated event IDs
- `marketTypeIds` (optional): Comma-separated market type codes

**Response:** Array of market catalogue objects with full market details.

---

#### Market Selections
```
GET /api/rest/market-selections?marketIds=1.123,1.456
```
Get all selections (runners) for specific markets.

**Query Parameters:**
- `marketIds` (optional): Comma-separated market IDs

**Response:** Array of selections with runner names and IDs.

---

#### Market Book
```
GET /api/rest/market-book?marketIds=1.123,1.456&selectionIds=123,456
```
Retrieve live pricing and market status for specific markets.

**Query Parameters:**
- `marketIds` (optional): Comma-separated market IDs
- `selectionIds` (optional): Comma-separated selection IDs

**Response:** Array of market book objects with current odds, volumes, and market status.

## Project Structure

```
betfair-api-wrapper-go/
├── internal/
│   ├── api/
│   │   ├── handlers/         # HTTP request handlers
│   │   │   ├── rest.go      # REST API handlers
│   │   │   └── stream.go    # WebSocket handlers
│   │   ├── middleware.go    # Auth, logging, CORS
│   │   └── models.go        # Request/response models
│   ├── betfair/
│   │   ├── rest/            # Betfair REST client
│   │   │   ├── auth.go
│   │   │   ├── endpoints.go
│   │   │   ├── enums.go
│   │   │   └── ...
│   │   └── stream/          # Betfair streaming client
│   │       ├── stream.go
│   │       └── types.go
│   ├── credentials/          # Credential management
│   ├── logger/              # Logging setup
│   └── util/                # Utilities
├── main.go
├── go.mod
├── go.sum
└── Dockerfile
```

## Docker Deployment

### Build Image
```bash
docker build -t betfair-wrapper:latest .
```

### Run Container
```bash
docker run -d \
  --name betfair-wrapper \
  -p 8080:8080 \
  --env-file .env \
  betfair-wrapper:latest
```

## Production Deployment

### Requirements
- Must be deployed in Australia or through Australian proxy/VPN
- HTTPS recommended for production
- Consider rate limiting at infrastructure level
- Monitor for Betfair API status

### Deployment Options
1. **Australian VPS** (DigitalOcean Sydney, AWS ap-southeast-2)
2. **Proxy through Australian endpoint**
3. **VPN tunnel** to Australian location

### Health Check Endpoint
```
GET /health
```
Returns service health status and Betfair connectivity.

## Development

### Running Tests
```bash
go test ./...
```

### Running with Hot Reload
```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run with hot reload
air
```

### Linting
```bash
golangci-lint run
```

## Logging

Logs are structured JSON for easy parsing:
```json
{
  "level": "info",
  "time": "2026-01-04T10:30:00Z",
  "msg": "Betfair request",
  "method": "listMarketBook",
  "marketId": "1.234567",
  "duration_ms": 142
}
```

## Error Handling

The service returns standardized error responses:
```json
{
  "error": "authentication_failed",
  "message": "Invalid session token",
  "code": 401
}
```

## Rate Limiting

Betfair enforces rate limits. This service implements:
- Request queuing to avoid exceeding limits
- Exponential backoff on rate limit errors
- Monitoring and alerting on limit approaches

## Security Considerations

- ⚠️ Never commit `.env` files or credentials
- 🔒 Use certificate-based auth in production
- 🛡️ Implement IP allowlisting if possible
- 🔐 Rotate session tokens regularly
- 📝 Log all authentication attempts

## Monitoring

Key metrics to monitor:
- Request latency to Betfair
- Error rates by endpoint
- Active WebSocket connections
- Session token expiry
- Rate limit consumption

## Troubleshooting

### "Geographic restriction" error
- Verify deployment location/proxy is in Australia
- Check IP geolocation
- Confirm VPN tunnel is active

### Authentication failures
- Verify credentials in `.env`
- Check session token validity
- Ensure app key is active

### Connection timeouts
- Check Betfair API status: https://status.betfair.com
- Verify network connectivity
- Review timeout configuration

## Contributing

1. Follow Go best practices and conventions
2. Add tests for new features
3. Update documentation
4. Run linters before committing

## License

Internal use only - part of proprietary trading platform.

## Support

For issues or questions, contact the trading platform team.