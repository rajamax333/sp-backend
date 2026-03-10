# SP Shop Backend

A clean architecture Go backend application with route-controller-service-database pattern.

## 📁 Project Structure

```
sp-shop-be/
├── config/              # Configuration management
│   └── config.go        # Environment configuration loader
├── controllers/         # HTTP request handlers
│   └── user_controller.go
├── database/           # Database connection and migrations
│   └── database.go
├── middleware/         # HTTP middleware
│   ├── cors.go
│   └── logger.go
├── models/            # Data models
│   ├── base.go
│   └── user.go
├── routes/            # Route definitions
│   ├── routes.go
│   └── user_routes.go
├── services/          # Business logic layer
│   └── user_service.go
├── utils/             # Utility functions
│   └── response.go
├── .env.example       # Environment variables template
├── .gitignore
├── go.mod
├── go.sum
└── main.go           # Application entry point
```

## 🏗️ Architecture

The project follows a clean architecture pattern:

1. **Routes** → Define API endpoints and map them to controllers
2. **Controllers** → Handle HTTP requests/responses and call services
3. **Services** → Contain business logic and interact with database
4. **Models** → Define data structures and database schema
5. **Database** → Handle database connections and migrations

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- MySQL database (or use Docker - see below)

### 🐳 Quick Start with Docker (Recommended)

The easiest way to run this project is with Docker:

```bash
# 1. Copy environment file
cp .env.docker .env

# 2. Start everything (backend + database)
docker-compose up -d

# 3. Check if it's running
curl http://localhost:8080/health
```

**That's it!** Your backend is running at http://localhost:8080 🎉

📚 **See [QUICK_START_DOCKER.md](QUICK_START_DOCKER.md) for detailed Docker instructions**

📚 **See [FREE_HOSTING_COMPARISON.md](FREE_HOSTING_COMPARISON.md) for free hosting options**

---

### Manual Installation (Without Docker)

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your environment variables:
   ```bash
   cp .env.example .env
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Set up MySQL database and update `.env` with your database credentials

5. Run the application:
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080` (or the port specified in your `.env` file)

---

## 🐳 Docker Deployment

### Local Development with Docker

```bash
# Start all services (backend + database)
docker-compose up -d

# View logs
docker-compose logs -f backend

# Stop services
docker-compose down
```

### Deploy to Production (Free Hosting)

We recommend **Railway.app** for free hosting:

1. Sign up at https://railway.app
2. Connect your GitHub repository
3. Add MySQL database
4. Set environment variables
5. Deploy automatically!

**See detailed guides:**
- 📖 [QUICK_START_DOCKER.md](QUICK_START_DOCKER.md) - Quick start guide
- 📖 [DOCKER_DEPLOYMENT.md](DOCKER_DEPLOYMENT.md) - Complete deployment guide
- 📖 [FREE_HOSTING_COMPARISON.md](FREE_HOSTING_COMPARISON.md) - Compare hosting options

---

## 📡 API Endpoints

### Health Check
- `GET /health` - Check server status

### Users
- `GET /api/v1/users` - Get all users
- `GET /api/v1/users/:id` - Get user by ID
- `POST /api/v1/users` - Create new user
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user

## 🔧 Environment Variables

See `.env.example` for all available configuration options.

## 📦 Dependencies

- **Gin** - HTTP web framework
- **GORM** - ORM library
- **godotenv** - Environment variable loader

## 🎯 Adding New Features

To add a new feature (e.g., Products):

1. Create model in `models/product.go`
2. Create service in `services/product_service.go`
3. Create controller in `controllers/product_controller.go`
4. Create routes in `routes/product_routes.go`
5. Register routes in `routes/routes.go`
6. Add model to migrations in `main.go`

## 📝 License

This project is licensed under the MIT License.

