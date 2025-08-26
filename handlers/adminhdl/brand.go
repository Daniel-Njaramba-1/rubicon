package adminhdl

import (
	"rubicon/models"
	"rubicon/services/adminsvc"
	"strconv"

	"github.com/labstack/echo/v4"
)

type BrandHandler struct {
	brandService *adminsvc.BrandService
}

func NewBrandHandler(brandService *adminsvc.BrandService) *BrandHandler {
	return &BrandHandler{brandService: brandService}
}

func (h *BrandHandler) CreateBrand(c echo.Context) error {
	var brand models.Brand
	if err := c.Bind(&brand); err != nil {
		return c.JSON(400, map[string]string{"error": "invalid request body"})
	}
	createdBrand, err := h.brandService.CreateBrand(&brand)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(201, createdBrand)
}

func (h *BrandHandler) GetBrandById(c echo.Context) error {
	idParam := c.Param("id")
	if idParam == "" {
		return c.JSON(400, map[string]string{"error": "missing id parameter"})
	}
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.JSON(400, map[string]string{"error": "invalid id parameter"})
	}
	brand, err := h.brandService.GetBrandById(id)
	if err != nil {
		return c.JSON(404, map[string]string{"error": "brand not found"})
	}
	return c.JSON(200, brand)
}

func (h *BrandHandler) GetAllBrands(c echo.Context) error {
	brands, err := h.brandService.GetAllBrands()
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(200, brands)
}

func (h *BrandHandler) UpdateBrand(c echo.Context) error {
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
	err = h.brandService.UpdateBrand(id, req.Name)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(200, map[string]string{"message": "brand updated successfully"})
}

func (h *BrandHandler) DeleteBrand(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]string{"error": "invalid id parameter"})
	}
	err = h.brandService.DeleteBrand(id)
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
	}
	return c.JSON(200, map[string]string{"message": "brand deleted successfully"})
}
