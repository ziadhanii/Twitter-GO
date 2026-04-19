# 🐦 Twitter Backend API

A modern Go REST API backend for Twitter-like functionality using:

- **Gin Framework** for HTTP routing
- **MySQL** for data persistence
- **Docker** for database containerization
- **bcrypt** for password hashing

## 📋 Architecture

```
Local Machine
├── Go App (localhost:8080) ← You run this
└── Docker Container
    └── MySQL (localhost:3306) ← Docker Compose starts this
```

## 🚀 Quick Start

### 1. Prerequisites

```bash
powershell -ExecutionPolicy Bypass -File check-requirements.ps1
```

Requirements:

- Go 1.24+
- Docker & Docker Compose
- MySQL Client (optional, for direct DB access)

### 2. Setup

```bash
# Copy example environment file
copy .env.example .env

# Start MySQL container
make docker-up

# Run migrations (create tables)
make migrate
```

### 3. Run Application

```bash
# Option A: Run directly
make run

# Option B: Run with live reload
make watch
```

The API will be available at `http://localhost:8080`

## 🛠 Available Commands

```bash
make help       # Show all available commands
make build      # Build the binary
make run        # Run the application
make test       # Run tests
make watch      # Live reload development
make docker-up  # Start MySQL container
make docker-down # Stop MySQL container
make migrate    # Run database migrations
make clean      # Clean build artifacts
```

## 📁 Project Structure

```
.
├── cmd/
│   └── main.go                  # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── dto/                     # Request/Response models
│   ├── handler/user/            # HTTP request handlers
│   ├── model/                   # Database models
│   ├── repository/user/         # Database layer
│   └── service/user/            # Business logic layer
├── pkg/
│   └── internalsql/mysql.go     # MySQL connection
├── db/
│   └── migrations/              # Database schema migrations
├── Makefile                     # Build commands
├── docker-compose.yml           # MySQL container config
├── .env.example                 # Example environment variables
├── check-requirements.ps1       # Local dependency checks
├── run-migrations.ps1           # Runs dbmate migrations
└── register.http                # REST Client request examples
```

## 🔌 API Endpoints

### User Registration

```http
POST /auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "username": "username",
  "password": "password123",
  "password_confirm": "password123"
}
```

**Response (201 Created):**

```json
{
  "id": 1
}
```

**Validation Rules:**

- Email: required, valid email format
- Username: required, 3-20 characters
- Password: required, minimum 6 characters
- Passwords must match

### Health Check

```http
GET /
```

**Response (200 OK):**

```json
{
  "message": "API is working"
}
```

## ⚙️ Configuration

All configuration is done through `.env` file:

```env
# Server
PORT=8080
APP_ENV=local

# Database (for local development)
BLUEPRINT_DB_HOST=localhost
BLUEPRINT_DB_PORT=3306
BLUEPRINT_DB_USERNAME=melkey
BLUEPRINT_DB_PASSWORD=password1234
BLUEPRINT_DB_DATABASE=blueprint
BLUEPRINT_DB_ROOT_PASSWORD=password4321

# Security
SECRET_JWT=your_secret_key_here

# Connection URL
DATABASE_URL=mysql://melkey:password1234@localhost:3306/blueprint
```

**⚠️ Important**: Never commit `.env` file to git. Use `.env.example` as template.

## 🐳 Docker Setup

This project uses **Docker for MySQL only**. The Go app runs locally.

### Start MySQL

```bash
docker compose up -d mysql_bp
```

### Stop MySQL

```bash
docker compose down
```

### View MySQL Logs

```bash
docker compose logs -f mysql_bp
```

## 🗄️ Database

### Create Tables

```bash
make migrate
```

### Access MySQL CLI

```bash
mysql -h localhost -u melkey -ppassword1234 blueprint
```

### View Tables

```sql
SHOW TABLES;
DESCRIBE users;
```

## 🧪 Testing

### API Testing with REST Client

1. Install VS Code extension: "REST Client"
2. Open `register.http`
3. Click "Send Request" to test endpoints

### Manual Testing with curl

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "password123",
    "password_confirm": "password123"
  }'
```

## 🔧 Troubleshooting

### MySQL Connection Errors

```bash
# Check if container is running
docker ps | grep mysql_bp

# Check logs
docker logs mysql_bp

# Test connection
mysql -h localhost -u melkey -ppassword1234 blueprint
```

### "Table doesn't exist" Error

```bash
# Run migrations
make migrate

# Verify tables were created
mysql -h localhost -u melkey -ppassword1234 blueprint -e "SHOW TABLES;"
```

### Port Already in Use

Change port in `.env`:

```env
PORT=8081  # Use different port
BLUEPRINT_DB_PORT=3307  # Use different MySQL port
```

Then update `docker-compose.yml` and restart.

## 📚 Additional Resources

- [Go Documentation](https://golang.org/doc/)
- [Gin Documentation](https://gin-gonic.com/)
- [MySQL Documentation](https://dev.mysql.com/doc/)
- [Docker Documentation](https://docs.docker.com/)

## 📝 Development Workflow

1. **Start MySQL**: `make docker-up`
2. **Create tables**: `make migrate`
3. **Start app with live reload**: `make watch`
4. **Test APIs**: Open `register.http` and click "Send Request"
5. **Make changes** to code (hot reload automatically)
6. **Stop**: Ctrl+C and `make docker-down`

## 📦 Dependencies

```
github.com/gin-gonic/gin          # HTTP framework
github.com/go-sql-driver/mysql    # MySQL driver
github.com/joho/godotenv          # .env file loader
golang.org/x/crypto/bcrypt        # Password hashing
```

## 📄 License

MIT License

## ❓ Questions?

Open an issue or update this README with your current workflow notes.
