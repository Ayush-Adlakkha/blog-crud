#!/bin/bash

# Test script for Blog CRUD API
echo "🧪 Testing Blog CRUD API..."

# Wait for API to be ready
echo "⏳ Waiting for API to be ready..."
sleep 10

# Test base URL
echo "📍 Testing base URL..."
curl -s http://localhost:8000/swagger/ > /dev/null
if [ $? -eq 0 ]; then
    echo "✅ API is running"
else
    echo "❌ API is not responding"
    exit 1
fi

# Test creating a blog post
echo "📝 Creating a blog post..."
CREATE_RESPONSE=$(curl -s -X POST http://localhost:8000/api/blog-post \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Blog Post",
    "description": "This is a test blog post",
    "body": "This is the body of the test blog post."
  }')

echo "Create response: $CREATE_RESPONSE"

# Extract the ID from the response (assuming it's the first created post with ID 1)
POST_ID=2

# Test getting all blog posts
echo "📋 Getting all blog posts..."
GET_ALL_RESPONSE=$(curl -s http://localhost:8000/api/blog-post)
echo "Get all response: $GET_ALL_RESPONSE"

# Test getting a specific blog post
echo "🔍 Getting blog post with ID $POST_ID..."
GET_ONE_RESPONSE=$(curl -s http://localhost:8000/api/blog-post/$POST_ID)
echo "Get one response: $GET_ONE_RESPONSE"

# Test updating a blog post
echo "✏️ Updating blog post with ID $POST_ID..."
UPDATE_RESPONSE=$(curl -s -X PATCH http://localhost:8000/api/blog-post/$POST_ID \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Test Blog Post",
    "body": "This is the updated body of the test blog post."
  }')
echo "Update response: $UPDATE_RESPONSE"

# Test deleting a blog post
echo "🗑️ Deleting blog post with ID $POST_ID..."
DELETE_RESPONSE=$(curl -s -X DELETE http://localhost:8000/api/blog-post/$POST_ID)
echo "Delete response: $DELETE_RESPONSE"

echo "🎉 API testing completed!"
