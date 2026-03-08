# FinFamily - Young Couples Family Finance Management Platform

A collaborative financial management platform designed specifically for young married couples who want to optimize their finances together.

## Features

- **Collaborative Budgeting**: Shared ledgers with real-time sync between partners
- **Transaction Management**: Track income and expenses with smart categorization
- **Budget Tracking**: Category-based budgets with alerts and progress visualization
- **Compound Interest Planning**: Interactive calculators for long-term wealth planning
- **Investment Tracking**: Portfolio management and performance analytics
- **Real-time Updates**: WebSocket-powered live synchronization

## Tech Stack

### Backend
- **Go 1.21** with Gin framework
- **PostgreSQL** for data persistence
- **Redis** for caching and real-time features
- **WebSocket** for live updates

### Frontend
- **Flutter** for cross-platform mobile and web

## Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Docker (optional)

### Using Docker

```bash
# Copy environment file
cp backend/.env.example backend/.env

# Start all services
docker-compose up -d

# Check logs
docker-compose logs -f backend
```

### Manual Setup

1. **Start PostgreSQL and Redis**
   ```bash
   # Using Docker
   docker run -d -p 5432:5432 -e POSTGRES_USER=finfamily -e POSTGRES_PASSWORD=finfamily_pass -e POSTGRES_DB=finfamily postgres:15-alpine
   docker run -d -p 6379:6379 redis:7-alpine
   ```

2. **Configure Backend**
   ```bash
   cd backend
   cp .env.example .env
   # Edit .env with your settings
   ```

3. **Install Dependencies and Run**
   ```bash
   cd backend
   go mod download
   go run cmd/api/server.go
   ```

The API will be available at `http://localhost:8080`

### Health Check

```bash
curl http://localhost:8080/health
```

## API Documentation

### Authentication

#### Register
```http
POST /api/v1/register
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

#### Login
```http
POST /api/v1/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "securepassword123"
}
```

### Ledgers

#### Create Ledger
```http
POST /api/v1/ledgers
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Family Finances",
  "type": "shared"
}
```

#### Generate Invite Code
```http
POST /api/v1/ledgers/{id}/invite
Authorization: Bearer <token>
```

#### Accept Invite
```http
POST /api/v1/ledgers/join
Authorization: Bearer <token>
Content-Type: application/json

{
  "code": "abc12345"
}
```

### Transactions

#### Create Transaction
```http
POST /api/v1/transactions
Authorization: Bearer <token>
Content-Type: application/json

{
  "ledger_id": "uuid",
  "type": "expense",
  "amount": 50.00,
  "category_id": "uuid",
  "description": "Grocery shopping",
  "occurred_at": "2026-03-08T12:00:00Z"
}
```

#### List Transactions
```http
GET /api/v1/transactions?ledger_id={uuid}
Authorization: Bearer <token>
```

### Budgets

#### Create Budget
```http
POST /api/v1/budgets
Authorization: Bearer <token>
Content-Type: application/json

{
  "ledger_id": "uuid",
  "category_id": "uuid",
  "name": "Monthly Groceries",
  "amount": 500.00,
  "period_type": "monthly",
  "start_date": "2026-03-01T00:00:00Z",
  "alert_threshold": 80,
  "rollover": false
}
```

#### List Budgets
```http
GET /api/v1/budgets?ledger_id={uuid}
Authorization: Bearer <token>
```

### WebSocket

Connect to real-time updates:

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/ws?token=<jwt_token>');

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  console.log(message.type, message.data);
};

// Subscribe to ledger updates
ws.send(JSON.stringify({
  type: 'subscribe_ledger',
  data: { ledger_id: 'uuid' }
}));
```

## Project Structure

```
fin_family/
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       ├── handlers/       # HTTP handlers
│   │       └── server.go       # Main server
│   ├── internal/
│   │   ├── auth/               # Authentication domain
│   │   ├── budget/             # Budget domain
│   │   ├── ledger/             # Ledger domain
│   │   ├── transaction/        # Transaction domain
│   │   ├── user/               # User domain
│   │   └── ws/                 # WebSocket hub
│   ├── pkg/
│   │   ├── config/             # Configuration
│   │   ├── database/           # Database connection & migrations
│   │   └── middleware/         # HTTP middleware
│   ├── go.mod
│   └── Dockerfile
├── frontend/                   # Flutter app (TODO)
├── docker-compose.yml
└── README.md
```

## Development

### Running Tests

```bash
cd backend
go test ./...
```

### Database Migrations

Migrations run automatically on startup. To add a new migration:

1. Add your migration to `backend/pkg/database/migrations.go`
2. Increment the version number
3. Restart the server

### Environment Variables

See `backend/.env.example` for all available configuration options.

## License

MIT License - see LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request
