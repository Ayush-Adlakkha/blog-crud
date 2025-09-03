# Blog CRUD API

A complete RESTful API for blog post management built with Go, Fiber, GORM, and PostgreSQL.

## Features

- **CRUD Operations**: Create, Read, Update, Delete blog posts
- **PostgreSQL Database**: Robust relational database with proper indexing
- **Docker Containerization**: Easy deployment with Docker Compose
- **Swagger Documentation**: Interactive API documentation
- **Structured Logging**: Comprehensive logging with Zap
- **Error Handling**: Proper error handling and responses
- **CORS Support**: Cross-origin resource sharing enabled
- **Health Checks**: Database health monitoring

## Tech Stack

- **Go 1.24**: Programming language
- **Fiber v2**: Fast HTTP web framework
- **GORM**: ORM for database operations
- **PostgreSQL**: Primary database
- **Docker & Docker Compose**: Containerization
- **Swagger**: API documentation
- **Zap**: Structured logging

## Quick Start

### Prerequisites

- Docker and Docker Compose installed
- Go 1.24+ (for local development)

### Running with Docker Compose

1. **Clone and navigate to the project**:
   ```bash
   cd blog-crud-api
   ```

2. **Start the services**:
   ```bash
   docker-compose up -d
   ```

3. **Check service status**:
   ```bash
   docker-compose ps
   ```

4. **View logs**:
   ```bash
   docker-compose logs -f blog-api
   ```

### API Endpoints

The API will be available at `http://localhost:8000`

#### Blog Post Endpoints

- `POST /api/blog-post` - Create a new blog post
- `GET /api/blog-post` - Get all blog posts
- `GET /api/blog-post/:id` - Get a specific blog post
- `PATCH /api/blog-post/:id` - Update a blog post
- `DELETE /api/blog-post/:id` - Delete a blog post

#### Documentation

- Swagger UI: `http://localhost:8000/swagger/`

### Example API Usage

#### Create a Blog Post
```bash
curl -X POST http://localhost:8000/api/blog-post \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Blog Post",
    "description": "A brief description of my blog post",
    "body": "This is the main content of my blog post..."
  }'
```

#### Get All Blog Posts
```bash
curl http://localhost:8000/api/blog-post
```

#### Get a Specific Blog Post
```bash
curl http://localhost:8000/api/blog-post/1
```

#### Update a Blog Post
```bash
curl -X PATCH http://localhost:8000/api/blog-post/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Blog Post Title",
    "body": "Updated content..."
  }'
```

#### Delete a Blog Post
```bash
curl -X DELETE http://localhost:8000/api/blog-post/1
```

## Local Development

### Setup

1. **Install dependencies**:
   ```bash
   go mod tidy
   ```

2. **Start PostgreSQL** (using Docker):
   ```bash
   docker-compose up postgres -d
   ```

3. **Run the application**:
   ```bash
   go run main.go
   ```

### Configuration

The application uses configuration files in the `manifest/` directory:

- `manifest/LOCAL/config.json` - Local development configuration
- `manifest/SIT/config.json` - SIT environment configuration
- `manifest/PROD/config.json` - Production configuration

### Database Schema

The `BlogPost` model includes:

- `ID` - Primary key (auto-increment)
- `Title` - Blog post title (required)
- `Description` - Brief description (required)
- `Body` - Main content (required)
- `CreatedAt` - Creation timestamp
- `UpdatedAt` - Last update timestamp
- `DeletedAt` - Soft delete timestamp

## Docker Services

### PostgreSQL Service
- **Image**: `postgres:15-alpine`
- **Port**: `5432`
- **Database**: `blog_db`
- **User**: `blog_user`
- **Password**: `blog_password`
- **Volume**: Persistent data storage
- **Health Check**: Automatic database readiness check

### Blog API Service
- **Port**: `8000`
- **Dependencies**: PostgreSQL (with health check)
- **Restart Policy**: `unless-stopped`
- **Volumes**: Configuration files mounted

## Environment Variables

- `ENV` - Environment (LOCAL, SIT, PROD)
- Database configuration is loaded from JSON files

## Testing

Run the test suite:

```bash
go test ./...
```

## Stopping Services

```bash
docker-compose down
```

To remove volumes as well:

```bash
docker-compose down -v
```

## Troubleshooting

### Database Connection Issues

1. **Check PostgreSQL status**:
   ```bash
   docker-compose logs postgres
   ```

2. **Verify database connectivity**:
   ```bash
   docker-compose exec postgres psql -U blog_user -d blog_db
   ```

3. **Check API logs**:
   ```bash
   docker-compose logs blog-api
   ```

### Port Conflicts

If port 8000 or 5432 is already in use:

1. **Stop conflicting services**
2. **Modify ports in docker-compose.yml**
3. **Restart services**

### Data Persistence

PostgreSQL data is persisted in a Docker volume. To reset:

```bash
docker-compose down -v
docker-compose up -d
```

## API Response Format

### Success Response
```json
{
  "status": "success",
  "message": "Operation completed successfully",
  "data": { ... }
}
```

### Error Response
```json
{
  "status": "error",
  "message": "Error description",
  "error": "Detailed error information"
}
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.
