package adminhdl

import (
	"fmt"
	"net/http"
	"path/filepath"
	"rubicon/models"
	"rubicon/services/adminsvc"
	"rubicon/util/imageHdl"
	"rubicon/util/logging"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	productService *adminsvc.ProductService
}

func NewProductHandler(productService *adminsvc.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

type ErrorResponse struct {
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

func (h *ProductHandler) GetProductCards(c echo.Context) error {
	pageID, err := strconv.Atoi(c.Param("page_id"))
	if err != nil || pageID < 1 {
		pageID = 1
	}

	// Get per_page parameter from query string (optional)
	perPageStr := c.QueryParam("per_page")
	perPage := 12 // default
	if perPageStr != "" {
		if p, err := strconv.Atoi(perPageStr); err == nil && p > 0 && p <= 100 {
			perPage = p
		}
	}

	// search / filter
	category := c.QueryParam("category")
	brand := c.QueryParam("brand")
	search := c.QueryParam("search")

	cards, err := h.productService.GetProductCards(pageID, perPage, category, brand, search)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product cards",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, cards)
}

// GetProductWithDetails handles GET /products/{id}
func (h *ProductHandler) GetProductWithDetails(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	details, err := h.productService.GetProductDetails(productID)
	if err != nil {
		if err.Error() == fmt.Sprintf("product with id %d not found", productID) {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Message: "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product details",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, details)
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	categoryID, err := strconv.Atoi(c.FormValue("category_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid category ID"})
	}

	brandID, err := strconv.Atoi(c.FormValue("brand_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid brand ID"})
	}

	quantity, err := strconv.Atoi(c.FormValue("quantity"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid stock quantity"})
	}

	name := c.FormValue("name")
	description := c.FormValue("description")
	image_url := ""

	file, err := c.FormFile("image")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid image file"})
	}

	if file != nil {
		src, err := file.Open()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to open image file"})
		}
		defer src.Close()

		filename := imageHdl.GenerateFilename(name)
		uploadDir, err := imageHdl.EnsureUploadDirectoryExists()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		imagePath := filepath.Join(uploadDir, filename)
		err = imageHdl.SaveImage(src, imagePath)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		image_url = filename
	}

	err = h.productService.CreateProduct(
		categoryID,
		brandID,
		name,
		description,
		image_url,
		quantity,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to create product",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Product created successfully",
	})
}

// UpdateProductDetails handles PUT /products/{id}
func (h *ProductHandler) UpdateProductDetails(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		CategoryID  int    `json:"category_id"`
		BrandID     int    `json:"brand_id"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	// Convert to models.Product
	updates := models.Product{
		ID:          productID,
		Name:        req.Name,
		Description: &req.Description,
		CategoryID:  req.CategoryID,
		BrandID:     req.BrandID,
	}

	err = h.productService.UpdateProductDetails(productID, updates)
	if err != nil {
		if err.Error() == fmt.Sprintf("product with id %d not found", productID) {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Message: "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to update product",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Product updated successfully",
	})
}

func (h *ProductHandler) GetPriceRecommendations(c echo.Context) error {
	logging.Log.Channel("admin").Info("get recomm called")
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	recommendations, err := h.productService.GetPriceRecommendations(productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product price recommendation",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, recommendations)
}

// UpdateProductPricing handles PUT /products/{id}/pricing
func (h *ProductHandler) UpdateProductPricing(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	var req struct {
		BasePrice float64 `json:"base_price"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	// Convert to models.ProductPricing
	pricing := models.ProductPricing{
		BasePrice: &req.BasePrice,
	}

	err = h.productService.UpdateProductPricing(productID, pricing)
	if err != nil {
		if err.Error() == fmt.Sprintf("product pricing not found for product %d", productID) {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Message: "Product pricing not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to update product pricing",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Product pricing updated successfully",
	})
}

// UpdateProductImage handles PUT /products/{id}/image
func (h *ProductHandler) UpdateProductImage(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	file, err := c.FormFile("image")
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "No image file provided",
			Error:   err.Error(),
		})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to open uploaded file",
			Error:   err.Error(),
		})
	}
	defer src.Close()

	filename := imageHdl.GenerateFilename(file.Filename)
	uploadDir, err := imageHdl.EnsureUploadDirectoryExists()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to prepare upload directory",
			Error:   err.Error(),
		})
	}

	imagePath := filepath.Join(uploadDir, filename)
	err = imageHdl.SaveImage(src, imagePath)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to save image",
			Error:   err.Error(),
		})
	}

	imageURL := imagePath
	err = h.productService.UpdateProductImagePath(productID, imageURL)
	if err != nil {
		// If database update fails, clean up the uploaded file
		imageHdl.DeleteImage(imagePath)

		if err.Error() == fmt.Sprintf("product image not found for product %d", productID) {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Message: "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to update product image in database",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "Image uploaded successfully",
		"image_url": imageURL,
	})
}

// Restock handles POST /products/{id}/restock
func (h *ProductHandler) Restock(c echo.Context) error {
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	var req struct {
		Quantity int `json:"quantity" validate:"required,min=1"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Validation failed",
			Error:   err.Error(),
		})
	}

	err = h.productService.Restock(productID, req.Quantity)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to restock product",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Product restocked successfully",
	})
}

// MarkProductAvailable handles PATCH /products/{id}/available
func (h *ProductHandler) MarkProductAvailable(c echo.Context) error {
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	err = h.productService.MarkProductAvailableForPurchase(productID)
	if err != nil {
		if err.Error() == fmt.Sprintf("product with id %d not found", productID) {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Message: "Product not found",
			})
		}
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Cannot mark product as available",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Product marked as available successfully",
	})
}

// UploadProductImage handles POST /products/{id}/upload-image
func (h *ProductHandler) UploadProductImage(c echo.Context) error {
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	// Get the uploaded file
	file, err := c.FormFile("image")
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "No image file provided",
			Error:   err.Error(),
		})
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to open uploaded file",
			Error:   err.Error(),
		})
	}
	defer src.Close()

	// Generate filename and ensure upload directory exists
	filename := imageHdl.GenerateFilename(file.Filename)
	uploadDir, err := imageHdl.EnsureUploadDirectoryExists()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to prepare upload directory",
			Error:   err.Error(),
		})
	}

	// Save the image
	destinationPath := fmt.Sprintf("%s/%s", uploadDir, filename)
	err = imageHdl.SaveImage(src, destinationPath)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to save image",
			Error:   err.Error(),
		})
	}

	// Update the product's image URL in the database
	imageURL := fmt.Sprintf("/storage/%s", filename)
	err = h.productService.UpdateProductImagePath(productID, imageURL)
	if err != nil {
		// If database update fails, clean up the uploaded file
		imageHdl.DeleteImage(destinationPath)

		if err.Error() == fmt.Sprintf("product image not found for product %d", productID) {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Message: "Product not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to update product image in database",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "Image uploaded successfully",
		"image_url": imageURL,
	})
}

// GetProductReviews handles GET /products/{id}/reviews
func (h *ProductHandler) GetProductReviews(c echo.Context) error {
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	reviews, err := h.productService.GetProductReviews(productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product reviews",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, reviews)
}

// GetProductSales handles GET /products/{id}/sales
func (h *ProductHandler) GetProductSales(c echo.Context) error {
	productIDStr := c.Param("id")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	sales, err := h.productService.GetProductSales(productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product sales",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, sales)
}

func (h *ProductHandler) UpdateMetrics(c echo.Context) error {
	if err := h.productService.UpdateAllProductMetrics(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to update product metrics",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Product metrics updated successfully",
	})
}

// GenerateCustomerInterestDiscounts handles POST /products/discounts/generate/customer-interest
func (h *ProductHandler) GenerateCustomerInterestDiscounts(c echo.Context) error {
	if err := h.productService.GenerateCustomerInterestDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate customer interest discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Customer interest discounts generated",
	})
}

// GeneratePurchaseFrequencyDiscounts handles POST /products/discounts/generate/purchase-frequency
func (h *ProductHandler) GeneratePurchaseFrequencyDiscounts(c echo.Context) error {
	if err := h.productService.GeneratePurchaseFrequencyDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate purchase frequency discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Purchase frequency discounts generated",
	})
}

// GenerateBundleDiscounts handles POST /products/discounts/generate/bundles
func (h *ProductHandler) GenerateBundleDiscounts(c echo.Context) error {
	if err := h.productService.GenerateBundleDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate bundle discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Bundle discounts generated",
	})
}

// GenerateFastVelocityDiscounts handles POST /products/discounts/generate/fast-velocity
func (h *ProductHandler) GenerateFastVelocityDiscounts(c echo.Context) error {
	if err := h.productService.GenerateFastVelocityDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate fast velocity discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Fast velocity discounts generated",
	})
}

// GenerateClearanceDiscounts handles POST /products/discounts/generate/clearance
func (h *ProductHandler) GenerateClearanceDiscounts(c echo.Context) error {
	if err := h.productService.GenerateClearanceDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate clearance discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Clearance discounts generated",
	})
} 

// GenerateCustomerInterestDiscounts handles POST /products/discounts/generate/customer-interest
func (h *ProductHandler) MockGenerateCustomerInterestDiscounts(c echo.Context) error {
	if err := h.productService.MockGenerateCustomerInterestDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate customer interest discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Customer interest discounts generated",
	})
}

// GeneratePurchaseFrequencyDiscounts handles POST /products/discounts/generate/purchase-frequency
func (h *ProductHandler) MockGeneratePurchaseFrequencyDiscounts(c echo.Context) error {
	if err := h.productService.MockGeneratePurchaseFrequencyDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate purchase frequency discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Purchase frequency discounts generated",
	})
}

// GenerateBundleDiscounts handles POST /products/discounts/generate/bundles
func (h *ProductHandler) MockGenerateBundleDiscounts(c echo.Context) error {
	if err := h.productService.MockGenerateBundleDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate bundle discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Bundle discounts generated",
	})
}

// GenerateFastVelocityDiscounts handles POST /products/discounts/generate/fast-velocity
func (h *ProductHandler) MockGenerateFastVelocityDiscounts(c echo.Context) error {
	if err := h.productService.MockGenerateFastVelocityDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate fast velocity discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Fast velocity discounts generated",
	})
}

// GenerateClearanceDiscounts handles POST /products/discounts/generate/clearance
func (h *ProductHandler) MockGenerateClearanceDiscounts(c echo.Context) error {
	if err := h.productService.MockGenerateClearanceDiscounts(); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to generate clearance discounts",
			Error:   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Clearance discounts generated",
	})
}

// GetProductInterestRankings handles GET /products/{id}/interest-rankings
func (h *ProductHandler) GetProductInterestRankings(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	limit := 10
	if l := c.QueryParam("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	rankings, err := h.productService.GetProductInterestRankings(productID, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product interest rankings",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, rankings)
}

// GetProductPurchaseFrequencies handles GET /products/{id}/purchase-frequencies
func (h *ProductHandler) GetProductPurchaseFrequencies(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	limit := 10
	if l := c.QueryParam("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}

	frequencies, err := h.productService.GetProductPurchaseFrequencies(productID, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product purchase frequencies",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, frequencies)
}

// GetProductBasketAffinities handles GET /products/{id}/basket-affinities
func (h *ProductHandler) GetProductBasketAffinities(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	affinities, err := h.productService.GetProductBasketAffinities(productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product basket affinities",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, affinities)
}

// GetProductDiscounts handles GET /products/{id}/discounts
func (h *ProductHandler) GetProductDiscounts(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	discounts, err := h.productService.GetProductDiscounts(productID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Message: "Failed to fetch product discounts",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, discounts)
}

// GetProductImage handles GET /products/{id}/image
func (h *ProductHandler) GetProductImage(c echo.Context) error {
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Message: "Invalid product ID",
			Error:   "Product ID must be a valid integer",
		})
	}

	imageURL, err := h.productService.GetProductImagePath(productID)
	if err != nil {
		return c.JSON(http.StatusNotFound, ErrorResponse{
			Message: "Image not found",
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"image_url": imageURL,
	})
}
