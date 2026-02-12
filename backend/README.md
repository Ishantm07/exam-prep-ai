# ExamPrep AI - Backend API

Production-ready REST API built with Go, Gin, GORM, and PostgreSQL for the ExamPrep AI platform.

## 🚀 Features

- **Authentication**: JWT-based auth with access & refresh tokens
- **Exam Management**: 6 exam categories (UPSC, SSC, Banking, Railway, State, Defense)
- **Test Engine**: Random question generation, timed tests, negative marking
- **Study Materials**: Markdown content with bookmarks and progress tracking
- **Video Library**: YouTube integration with watch history
- **Progress Analytics**: Dashboard stats, subject performance, achievements, streaks
- **Security**: Bcrypt password hashing, CORS, middleware protection

## 📁 Project Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── database/                # Database connection & migrations
│   ├── models/                  # GORM models
│   ├── handlers/                # HTTP request handlers
│   ├── middleware/              # Auth, CORS middleware
│   ├── routes/                  # Route definitions
│   └── utils/                   # JWT, password, response utilities
├── .env.example                 # Environment variables template
├── go.mod                       # Go dependencies
└── README.md                    # This file
```

## 🛠️ Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin Web Framework
- **ORM**: GORM
- **Database**: PostgreSQL 14+
- **Authentication**: JWT (golang-jwt/jwt)
- **Password**: bcrypt

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher
- Git

## ⚙️ Installation

### 1. Clone the repository

```bash
cd backend
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Setup environment variables

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=examprep_ai

# JWT
JWT_SECRET=your-super-secret-key-change-this
JWT_EXPIRY=24h

# Server
APP_PORT=8080
APP_ENV=development
```

### 4. Setup database

```bash
# Create database
psql -U postgres -c "CREATE DATABASE examprep_ai;"

# Run schema
psql -U postgres -d examprep_ai -f ../database/schema.sql

# Load seed data
psql -U postgres -d examprep_ai -f ../database/seeds.sql
```

### 5. Run the server

```bash
go run cmd/server/main.go
```

Server will start on `http://localhost:8080`

## 🔌 API Endpoints

### Authentication

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/auth/signup` | Register new user | No |
| POST | `/api/v1/auth/login` | Login user | No |
| GET | `/api/v1/auth/profile` | Get user profile | Yes |
| POST | `/api/v1/auth/logout` | Logout user | Yes |

### Exams & Subjects

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/exams` | List all exam categories | No |
| GET | `/api/v1/exams/:id` | Get exam details | No |
| GET | `/api/v1/exams/:id/subjects` | Get subjects for exam | Yes |

### Questions

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/questions` | List questions (with filters) | Yes |
| GET | `/api/v1/questions/:id` | Get question details | Yes |

**Query Parameters:**
- `subject_id` - Filter by subject
- `topic_id` - Filter by topic
- `difficulty` - Filter by difficulty (easy/medium/hard)
- `page` - Page number (default: 1)
- `page_size` - Items per page (default: 20, max: 100)

### Tests

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/tests/start` | Start new test | Yes |
| GET | `/api/v1/tests` | List user's tests | Yes |
| GET | `/api/v1/tests/:id` | Get test details | Yes |
| POST | `/api/v1/tests/:id/submit` | Submit test | Yes |

### Study Materials

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/materials` | List materials | Yes |
| GET | `/api/v1/materials/:id` | Get material content | Yes |
| POST | `/api/v1/materials/:id/bookmark` | Toggle bookmark | Yes |

### Videos

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/videos` | List videos | Yes |
| GET | `/api/v1/videos/:id` | Get video details | Yes |
| POST | `/api/v1/videos/:id/watch` | Record watch history | Yes |
| POST | `/api/v1/videos/:id/bookmark` | Toggle bookmark | Yes |

### Progress & Analytics

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/progress/dashboard` | Get dashboard stats | Yes |
| GET | `/api/v1/progress/subjects` | Subject-wise performance | Yes |
| GET | `/api/v1/progress/achievements` | User achievements | Yes |
| GET | `/api/v1/progress/streak` | Study streak info | Yes |

### Health Check

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/health` | Server health status | No |

## 📝 API Usage Examples

### Signup

```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "full_name": "John Doe",
    "target_exam": "UPSC CSE"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Start Test

```bash
curl -X POST http://localhost:8080/api/v1/tests/start \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "exam_category_id": 1,
    "subject_id": 1,
    "difficulty_level": "medium",
    "question_count": 25
  }'
```

### Get Dashboard

```bash
curl -X GET http://localhost:8080/api/v1/progress/dashboard \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/handlers
```

## 🐳 Docker

### Build image

```bash
docker build -t examprep-api .
```

### Run container

```bash
docker run -p 8080:8080 \
  -e DB_HOST=host.docker.internal \
  -e DB_PASSWORD=your_password \
  -e JWT_SECRET=your_secret \
  examprep-api
```

### Docker Compose

```bash
docker-compose up -d
```

## 📦 Deployment

### Build for production

```bash
CGO_ENABLED=0 GOOS=linux go build -o server cmd/server/main.go
```

### Environment variables (Production)

```env
APP_ENV=production
DB_HOST=your-db-host
DB_PASSWORD=strong-password
JWT_SECRET=strong-secret-key
CORS_ALLOWED_ORIGINS=https://yourdomain.com
```

## 🔒 Security

- Passwords hashed with bcrypt (cost: 10)
- JWT tokens with expiration
- CORS protection
- SQL injection prevention (GORM)
- Input validation (Gin binding)

## 📊 Database Schema

See `../database/DATABASE_ARCHITECTURE.md` for complete schema documentation.

**Key Tables:**
- `users` - User accounts
- `exam_categories` - Exam types (UPSC, SSC, etc.)
- `subjects` - Subjects per exam
- `questions` - Question bank
- `test_attempts` - User test sessions
- `study_materials` - Study content
- `videos` - Video library
- `user_achievements` - Gamification

## 🤝 Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For issues and questions:
- Create an issue on GitHub
- Email: support@examprep.ai

## 🗺️ Roadmap

- [ ] WebSocket support for real-time features
- [ ] Redis caching layer
- [ ] Rate limiting
- [ ] Admin panel APIs
- [ ] Bulk question import
- [ ] AI-powered recommendations
- [ ] Mobile app APIs

---

**Built with ❤️ using Go**
