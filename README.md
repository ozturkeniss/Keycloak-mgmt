# Keycloak Microservices Management

A comprehensive microservices architecture implementation featuring Keycloak authentication, built with Go and containerized with Docker. This project demonstrates modern microservices patterns including API Gateway, service-to-service communication, and centralized authentication.

## Architecture Overview

```mermaid
graph TB
    subgraph "Client Layer"
        Web["Web Application"]
        Mobile["Mobile Application"]
        API["API Clients"]
    end
    
    subgraph "API Gateway"
        KrakenD["KrakenD Gateway<br/>:8000"]
    end
    
    subgraph "Microservices"
        PS["Product Service<br/>:8081"]
        BS["Basket Service<br/>:8082"]
        PYS["Payment Service<br/>:8083"]
    end
    
    subgraph "Authentication"
        KC["Keycloak<br/>:8080"]
    end
    
    subgraph "Data Layer"
        PG["PostgreSQL<br/>:5432"]
        RD["Redis<br/>:6379"]
    end
    
    Web --> KrakenD
    Mobile --> KrakenD
    API --> KrakenD
    
    KrakenD --> PS
    KrakenD --> BS
    KrakenD --> PYS
    
    PS --> KC
    BS --> KC
    PYS --> KC
    
    PS --> PG
    BS --> PG
    PYS --> PG
    
    PS --> RD
    BS --> RD
```

## Service Interaction Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant G as API Gateway
    participant K as Keycloak
    participant P as Product Service
    participant B as Basket Service
    participant Y as Payment Service
    participant D as Database
    
    Note over C,D: Authentication Flow
    C->>G: POST /auth/login
    G->>K: Validate credentials
    K-->>G: JWT Token
    G-->>C: Access Token
    
    Note over C,D: Product Management
    C->>G: GET /api/products
    G->>P: Forward request
    P->>D: Query products
    D-->>P: Product data
    P-->>G: Product list
    G-->>C: Products response
    
    Note over C,D: Shopping Cart Flow
    C->>G: POST /api/basket/items (with JWT)
    G->>K: Validate token
    K-->>G: Token valid
    G->>B: Add item to basket
    B->>P: Verify product details
    P-->>B: Product info
    B->>D: Store basket item
    D-->>B: Success
    B-->>G: Basket updated
    G-->>C: Success response
    
    Note over C,D: Payment Processing
    C->>G: POST /api/payments/from-basket (with JWT)
    G->>Y: Create payment
    Y->>B: Get basket items
    B-->>Y: Basket data
    Y->>P: Verify stock
    P-->>Y: Stock available
    Y->>D: Create payment record
    D-->>Y: Payment created
    Y->>B: Clear basket
    B-->>Y: Basket cleared
    Y-->>G: Payment response
    G-->>C: Payment confirmation
```

## Database Schema

```mermaid
erDiagram
    PRODUCTS {
        uint id PK
        string name
        string description
        float price
        int stock
        string category
        string image_url
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }
    
    BASKETS {
        uint id PK
        string user_id
        float total
        timestamp created_at
        timestamp updated_at
    }
    
    BASKET_ITEMS {
        uint id PK
        uint basket_id FK
        uint product_id FK
        int quantity
        float price
        float subtotal
        timestamp created_at
        timestamp updated_at
    }
    
    PAYMENTS {
        uint id PK
        string user_id
        string order_id
        float amount
        string currency
        string status
        string method
        string transaction_id
        text provider_response
        timestamp created_at
        timestamp updated_at
    }
    
    PAYMENT_ITEMS {
        uint id PK
        uint payment_id FK
        uint product_id FK
        int quantity
        float unit_price
        float total
    }
    
    BASKETS ||--o{ BASKET_ITEMS : contains
    PRODUCTS ||--o{ BASKET_ITEMS : "referenced by"
    PAYMENTS ||--o{ PAYMENT_ITEMS : contains
    PRODUCTS ||--o{ PAYMENT_ITEMS : "referenced by"
```

## Features

### Core Services
- **Product Service**: Complete CRUD operations for product management with category support and Redis caching
- **Basket Service**: Shopping cart functionality with real-time product validation
- **Payment Service**: Payment processing with multiple payment methods and order management

### Infrastructure
- **API Gateway**: KrakenD for unified API access with CORS support and request routing
- **Authentication**: Keycloak integration for JWT-based authentication and role-based authorization
- **Caching**: Redis implementation for improved performance
- **Database**: PostgreSQL with GORM for robust data persistence

### Security
- JWT token validation across all protected endpoints
- Role-based access control (Admin/User roles)
- Secure service-to-service communication

## Technology Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| **Backend** | Go 1.23 | Microservices implementation |
| **API Gateway** | KrakenD | Request routing and aggregation |
| **Authentication** | Keycloak | Identity and access management |
| **Database** | PostgreSQL | Primary data storage |
| **Caching** | Redis | Performance optimization |
| **Containerization** | Docker & Docker Compose | Service orchestration |
| **HTTP Framework** | Gin | REST API development |
| **ORM** | GORM | Database operations |

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Go 1.23+ (for local development)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/ozturkeniss/Keycloak-mgmt.git
cd Keycloak-mgmt
```

2. Start all services:
```bash
docker-compose up -d
```

3. Verify services are running:
```bash
./scripts/test-services.sh
```

### Service Endpoints

| Service | Port | Health Check |
|---------|------|--------------|
| API Gateway | 8000 | `GET /health` |
| Product Service | 8081 | `GET /health` |
| Basket Service | 8082 | `GET /health` |
| Payment Service | 8083 | `GET /health` |
| Keycloak | 8080 | Web Console |
| PostgreSQL | 5432 | Database |
| Redis | 6379 | Cache |

## API Documentation

### Authentication Endpoints
```bash
# Get access token
POST /realms/microservices/protocol/openid-connect/token
```

### Product Management
```bash
# Public endpoints
GET    /api/products              # List all products
GET    /api/products/{id}         # Get product by ID
GET    /api/products/categories   # List categories

# Admin endpoints (requires admin role)
POST   /api/admin/products        # Create product
PUT    /api/admin/products/{id}   # Update product
DELETE /api/admin/products/{id}   # Delete product
```

### Basket Operations
```bash
# Authenticated endpoints
GET    /api/basket                # Get user basket
POST   /api/basket/items          # Add item to basket
PUT    /api/basket/items/{id}     # Update item quantity
DELETE /api/basket/items/{id}     # Remove item
DELETE /api/basket                # Clear basket
```

### Payment Processing
```bash
# User endpoints
POST   /api/payments              # Create manual payment
POST   /api/payments/from-basket  # Create payment from basket
POST   /api/payments/{id}/process # Process payment
GET    /api/payments/my           # Get user payments
GET    /api/payments/{id}         # Get payment details

# Admin endpoints
GET    /api/admin/payments        # List all payments
```

## Configuration

### Environment Variables

Create a `.env` file with the following configuration:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=microservices_db

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# Keycloak Configuration
KEYCLOAK_URL=http://localhost:8080
KEYCLOAK_REALM=microservices
KEYCLOAK_CLIENT_ID=microservices-client
KEYCLOAK_CLIENT_SECRET=your-client-secret

# Service Ports
PRODUCT_SERVICE_PORT=8081
BASKET_SERVICE_PORT=8082
PAYMENT_SERVICE_PORT=8083

# JWT Configuration
JWT_SECRET=your-jwt-secret-key
```

### Keycloak Setup

Run the setup script and follow the instructions:
```bash
./scripts/setup-keycloak.sh
```

Manual configuration steps:
1. Access Keycloak Admin Console at `http://localhost:8080/admin`
2. Login with `admin/admin`
3. Create realm: `microservices`
4. Create client: `microservices-client`
5. Configure client settings and obtain client secret
6. Create roles: `admin`, `user`
7. Create test users and assign roles

## Development

### Project Structure
```
cmd/
├── product-service/    # Product service main
├── basket-service/     # Basket service main
└── payment-service/    # Payment service main

internal/
├── auth/              # Keycloak authentication
├── config/            # Configuration management
├── database/          # Database connections
├── product/           # Product domain logic
├── basket/            # Basket domain logic
└── payment/           # Payment domain logic

scripts/
├── test-services.sh   # Service testing
└── setup-keycloak.sh  # Keycloak setup guide
```

### Building Services

```bash
# Build all services
make build

# Run individual services locally
make run-product
make run-basket
make run-payment

# Run tests
make test
```

### Docker Commands

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f [service-name]

# Stop services
docker-compose down

# Rebuild services
docker-compose build
```

## Testing

### Automated Testing
```bash
# Run health checks and basic API tests
./scripts/test-services.sh
```

### Manual Testing
```bash
# Get products
curl http://localhost:8000/api/products

# Get access token
curl -X POST 'http://localhost:8080/realms/microservices/protocol/openid-connect/token' \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  -d 'grant_type=password' \
  -d 'client_id=microservices-client' \
  -d 'client_secret=your-client-secret' \
  -d 'username=testuser' \
  -d 'password=password'

# Use token for authenticated requests
curl -H "Authorization: Bearer <access_token>" \
  http://localhost:8000/api/basket
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions, please create an issue in the GitHub repository.

---

**Built with Go and modern microservices architecture patterns**
