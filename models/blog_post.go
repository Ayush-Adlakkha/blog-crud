package models

import (
	"time"

	"gorm.io/gorm"
)

// BlogPost represents a blog post in the system
type BlogPost struct {
	ID          uint           `json:"id" gorm:"primaryKey" example:"1"`
	Title       string         `json:"title" binding:"required" example:"My First Blog Post"`
	Description string         `json:"description" binding:"required" example:"This is a brief description of my blog post"`
	Body        string         `json:"body" binding:"required" example:"This is the main content of my blog post..."`
	CreatedAt   time.Time      `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time      `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// CreateBlogPostRequest represents the request body for creating a blog post
type CreateBlogPostRequest struct {
	Title       string `json:"title" binding:"required" example:"My First Blog Post"`
	Description string `json:"description" binding:"required" example:"This is a brief description of my blog post"`
	Body        string `json:"body" binding:"required" example:"This is the main content of my blog post..."`
}

// UpdateBlogPostRequest represents the request body for updating a blog post
type UpdateBlogPostRequest struct {
	Title       *string `json:"title,omitempty" example:"Updated Blog Post Title"`
	Description *string `json:"description,omitempty" example:"Updated description"`
	Body        *string `json:"body,omitempty" example:"Updated blog post content..."`
}

// BlogPostResponse represents the response for blog post operations
type BlogPostResponse struct {
	Status  string    `json:"status" example:"success"`
	Message string    `json:"message" example:"Blog post created successfully"`
	Data    *BlogPost `json:"data,omitempty"`
}

// BlogPostsResponse represents the response for multiple blog posts
type BlogPostsResponse struct {
	Status  string     `json:"status" example:"success"`
	Message string     `json:"message" example:"Blog posts retrieved successfully"`
	Data    []BlogPost `json:"data"`
	Count   int        `json:"count" example:"5"`
}
