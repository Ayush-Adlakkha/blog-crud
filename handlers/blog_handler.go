package handlers

import (
	"strconv"

	"blog-crud-api/database"
	"blog-crud-api/models"

	"github.com/gofiber/fiber/v2"
)

// CreateBlogPost creates a new blog post
// @Summary Create a new blog post
// @Description Create a new blog post with title, description, and body
// @Tags blog-posts
// @Accept json
// @Produce json
// @Param blog_post body models.CreateBlogPostRequest true "Blog post data"
// @Success 201 {object} models.BlogPostResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/blog-post [post]
func CreateBlogPost(c *fiber.Ctx) error {
	var request models.CreateBlogPostRequest

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	// Validate required fields
	if request.Title == "" || request.Description == "" || request.Body == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Title, description, and body are required",
		})
	}

	blogPost := models.BlogPost{
		Title:       request.Title,
		Description: request.Description,
		Body:        request.Body,
	}

	db := database.GetDB()
	if err := db.Create(&blogPost).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to create blog post",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.BlogPostResponse{
		Status:  "success",
		Message: "Blog post created successfully",
		Data:    &blogPost,
	})
}

// GetAllBlogPosts retrieves all blog posts
// @Summary Get all blog posts
// @Description Retrieve all blog posts from the database
// @Tags blog-posts
// @Produce json
// @Success 200 {object} models.BlogPostsResponse
// @Failure 500 {object} map[string]interface{}
// @Router /api/blog-post [get]
func GetAllBlogPosts(c *fiber.Ctx) error {
	var blogPosts []models.BlogPost

	db := database.GetDB()
	if err := db.Order("created_at DESC").Find(&blogPosts).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve blog posts",
			"error":   err.Error(),
		})
	}

	return c.JSON(models.BlogPostsResponse{
		Status:  "success",
		Message: "Blog posts retrieved successfully",
		Data:    blogPosts,
		Count:   len(blogPosts),
	})
}

// GetBlogPostByID retrieves a single blog post by ID
// @Summary Get a blog post by ID
// @Description Retrieve a specific blog post by its ID
// @Tags blog-posts
// @Produce json
// @Param id path int true "Blog post ID"
// @Success 200 {object} models.BlogPostResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/blog-post/{id} [get]
func GetBlogPostByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid blog post ID",
			"error":   err.Error(),
		})
	}

	var blogPost models.BlogPost
	db := database.GetDB()
	if err := db.First(&blogPost, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Blog post not found",
			"error":   err.Error(),
		})
	}

	return c.JSON(models.BlogPostResponse{
		Status:  "success",
		Message: "Blog post retrieved successfully",
		Data:    &blogPost,
	})
}

// UpdateBlogPost updates an existing blog post
// @Summary Update a blog post
// @Description Update an existing blog post by ID
// @Tags blog-posts
// @Accept json
// @Produce json
// @Param id path int true "Blog post ID"
// @Param blog_post body models.UpdateBlogPostRequest true "Updated blog post data"
// @Success 200 {object} models.BlogPostResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/blog-post/{id} [patch]
func UpdateBlogPost(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid blog post ID",
			"error":   err.Error(),
		})
	}

	var request models.UpdateBlogPostRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	var blogPost models.BlogPost
	db := database.GetDB()
	if err := db.First(&blogPost, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Blog post not found",
			"error":   err.Error(),
		})
	}

	// Update only provided fields
	if request.Title != nil {
		blogPost.Title = *request.Title
	}
	if request.Description != nil {
		blogPost.Description = *request.Description
	}
	if request.Body != nil {
		blogPost.Body = *request.Body
	}

	if err := db.Save(&blogPost).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to update blog post",
			"error":   err.Error(),
		})
	}

	return c.JSON(models.BlogPostResponse{
		Status:  "success",
		Message: "Blog post updated successfully",
		Data:    &blogPost,
	})
}

// DeleteBlogPost deletes a blog post by ID
// @Summary Delete a blog post
// @Description Delete a blog post by its ID
// @Tags blog-posts
// @Produce json
// @Param id path int true "Blog post ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/blog-post/{id} [delete]
func DeleteBlogPost(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid blog post ID",
			"error":   err.Error(),
		})
	}

	var blogPost models.BlogPost
	db := database.GetDB()
	if err := db.First(&blogPost, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Blog post not found",
			"error":   err.Error(),
		})
	}

	if err := db.Delete(&blogPost).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to delete blog post",
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Blog post deleted successfully",
	})
}
