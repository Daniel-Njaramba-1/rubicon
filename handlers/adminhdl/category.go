package adminhdl

import (
	"rubicon/models"
	"rubicon/services/adminsvc"
	"strconv"

	"github.com/labstack/echo/v4"
)

type CategoryHandler struct {
	categoryService *adminsvc.CategoryService
}

func NewCategoryHandler(categoryService *adminsvc.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) CreateCategory(c echo.Context) error {
	var category models.Category
	if err := c.Bind(&category); err != nil {
		return c.JSON(400, map[string]string{"error": "invalid request body"})
	}
	createdCategory, err := h.categoryService.CreateCategory(&category)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(201, createdCategory)
}

func (h *CategoryHandler) GetCategoryById(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return c.JSON(400, map[string]string{"error": "missing id parameter"})
	}
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(400, map[string]string{"error": "invalid id parameter"})
	}
	category, err := h.categoryService.GetCategoryById(id)
	if err != nil {
		return c.JSON(404, map[string]string{"error": "category not found"})
	}
	return c.JSON(200, category)
}

func (h *CategoryHandler) GetAllCategories(c echo.Context) error {
	categories, err := h.categoryService.GetAllCategories()
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(200, categories)
}

func (h *CategoryHandler) UpdateCategory(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]string{"error": "invalid id parameter"})
	}
	var req struct {
		Name string `json:"name"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]string{"error": "invalid request body"})
	}

	if req.Name == "" {
		return c.JSON(400, map[string]string{"error": "missing name field"})
	}

	err = h.categoryService.UpdateCategory(id, req.Name)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(200, map[string]string{"message": "category updated successfully"})
}

func (h *CategoryHandler) DeleteCategory(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]string{"error": "invalid id parameter"})
	}

	err = h.categoryService.DeleteCategory(id)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(200, map[string]string{"message": "category deleted successfully"})
}