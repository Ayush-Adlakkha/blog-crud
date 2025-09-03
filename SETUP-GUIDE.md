# Blog CRUD API - Complete Setup Guide

This guide provides step-by-step instructions to set up and run the complete Blog CRUD API with PostgreSQL using Docker Compose.

## 🚀 Quick Start (Recommended)

### 1. Prerequisites
- Docker and Docker Compose installed
- Git (for cloning the repository)

### 2. Start Everything with One Command
```bash
# Navigate to the project directory
cd blog-crud-api

# Start all services
docker-compose up -d

# Check service status
docker-compose ps

# View logs
docker-compose logs -f blog-api
```

### 3. Verify Installation
```bash
# Test health endpoint
curl http://localhost:8000/health

# Test Swagger documentation
open http://localhost:8000/swagger/
```

## 📋 What's Included

### Services
- **PostgreSQL Database** (port 5432)
  - Database: `blog_db`
  - User: `blog_user`
  - Password: `blog_password`
  - Persistent data storage
  - Health checks enabled

- **Blog API** (port 8000)
  - Go Fiber web framework
  - GORM ORM with PostgreSQL
  - Swagger documentation
  - Health monitoring
  - CORS enabled
  - Structured logging

### Features
- ✅ Complete CRUD operations for blog posts
- ✅ PostgreSQL database with proper indexing
- ✅ Docker containerization
- ✅ Health checks and monitoring
- ✅ API documentation (Swagger)
- ✅ Error handling and validation
- ✅ Connection pooling
- ✅ Soft deletes
- ✅ Timestamp tracking

## 🔧 Configuration

### Database Configuration
Located in `manifest/LOCAL/config.json`:
```json
{
  "backendUrl": "localhost",
  "env": "LOCAL",
  "database": {
    "username": "blog_user",
    "password": "blog_password",
    "host": "postgres",
    "port": "5432",
    "databaseName": "blog_db",
    "maxConn": 100,
    "connTimeout": 10
  },
  "show_logs": true
}
```

### Environment Variables
- `ENV`: Environment (LOCAL, SIT, PROD)
- Database settings are loaded from JSON configuration files

## 🧪 Testing the API

### Manual Testing
```bash
# Create a blog post
curl -X POST http://localhost:8000/api/blog-post \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Blog Post",
    "description": "A brief description",
    "body": "This is the main content..."
  }'

# Get all blog posts
curl http://localhost:8000/api/blog-post

# Get a specific blog post
curl http://localhost:8000/api/blog-post/1

# Update a blog post
curl -X PATCH http://localhost:8000/api/blog-post/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "body": "Updated content..."
  }'

# Delete a blog post
curl -X DELETE http://localhost:8000/api/blog-post/1
```

### Automated Testing
```bash
# Run the test script
./test-api.sh
```

## 📊 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/swagger/` | API documentation |
| POST | `/api/blog-post` | Create blog post |
| GET | `/api/blog-post` | Get all blog posts |
| GET | `/api/blog-post/:id` | Get specific blog post |
| PATCH | `/api/blog-post/:id` | Update blog post |
| DELETE | `/api/blog-post/:id` | Delete blog post |

## 🗄️ Database Schema

### BlogPost Table
```sql
CREATE TABLE blog_posts (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);
```

## 🔍 Monitoring and Debugging

### View Logs
```bash
# API logs
docker-compose logs -f blog-api

# Database logs
docker-compose logs -f postgres

# All logs
docker-compose logs -f
```

### Database Access
```bash
# Connect to PostgreSQL
docker-compose exec postgres psql -U blog_user -d blog_db

# List tables
\dt

# Query blog posts
SELECT * FROM blog_posts;
```

### Health Monitoring
```bash
# Check API health
curl http://localhost:8000/health

# Check database connectivity
docker-compose exec postgres pg_isready -U blog_user -d blog_db
```

## 🛠️ Development

### Local Development Setup
```bash
# Start only PostgreSQL
docker-compose up postgres -d

# Run API locally
go mod tidy
go run main.go
```

### Building and Running
```bash
# Build the application
go build -o main .

# Run the application
./main
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## 🐳 Docker Commands

### Service Management
```bash
# Start services
docker-compose up -d

# Stop services
docker-compose down

# Restart services
docker-compose restart

# View service status
docker-compose ps

# Remove everything (including volumes)
docker-compose down -v
```

### Container Access
```bash
# Access API container
docker-compose exec blog-api sh

# Access database container
docker-compose exec postgres psql -U blog_user -d blog_db
```

## 🔧 Troubleshooting

### Common Issues

#### 1. Port Already in Use
```bash
# Check what's using the port
lsof -i :8000
lsof -i :5432

# Stop conflicting services or change ports in docker-compose.yml
```

#### 2. Database Connection Issues
```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# Check database logs
docker-compose logs postgres

# Test database connectivity
docker-compose exec postgres pg_isready -U blog_user -d blog_db
```

#### 3. API Not Responding
```bash
# Check API logs
docker-compose logs blog-api

# Check if API container is running
docker-compose ps blog-api

# Test health endpoint
curl http://localhost:8000/health
```

#### 4. Permission Issues
```bash
# Fix file permissions
chmod +x test-api.sh

# Reset Docker volumes
docker-compose down -v
docker-compose up -d
```

### Reset Everything
```bash
# Stop and remove everything
docker-compose down -v

# Remove all images
docker rmi $(docker images -q blog-crud-api_blog-api)

# Start fresh
docker-compose up -d
```

## 📈 Performance

### Database Optimization
- Connection pooling configured
- Proper indexing on primary keys
- Soft deletes for data integrity

### API Optimization
- Fiber framework for high performance
- GORM for efficient database operations
- Structured logging for monitoring

## 🔒 Security

### Database Security
- Isolated network
- Non-root database user
- Password-protected access

### API Security
- Input validation
- Error handling
- CORS configuration
- Health monitoring

## 📝 Next Steps

1. **Add Authentication**: Implement JWT-based authentication
2. **Add Rate Limiting**: Implement API rate limiting
3. **Add Caching**: Implement Redis caching
4. **Add Monitoring**: Implement Prometheus metrics
5. **Add CI/CD**: Set up automated testing and deployment
6. **Add Backup**: Implement database backup strategies

## 📞 Support

For issues or questions:
1. Check the troubleshooting section
2. Review the logs: `docker-compose logs`
3. Test the health endpoint: `curl http://localhost:8000/health`
4. Check the Swagger documentation: `http://localhost:8000/swagger/`

---

**Happy Coding! 🚀**
