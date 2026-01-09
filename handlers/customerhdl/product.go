package customerhdl

import (
	"net/http"
	"rubicon/models"
	"rubicon/services/customersvc"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	productService *customersvc.ProductService
}

func NewProductHandler(productService *customersvc.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) GetProductCards(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	pageID, _ := strconv.Atoi(c.Param("page_id"))
	if pageID < 1 {
		pageID = 1
	}
	perPage := 12
	if pp := c.QueryParam("per_page"); pp != "" {
		if v, err := strconv.Atoi(pp); err == nil && v > 0 && v <= 100 {
			perPage = v
		}
	}

	category := c.QueryParam("category")
	brand := c.QueryParam("brand")
	search := c.QueryParam("search")
	discounted := c.QueryParam("discounted") == "true"
	inBundle := c.QueryParam("in_bundle") == "true"

	page, err := h.productService.GetProductCards(userID, pageID, perPage, category, brand, search, discounted, inBundle)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, page)
}

func (h *ProductHandler) GetBundles(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
    if !ok {
        return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
    }

    bundles, err := h.productService.GetBundles(userID)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
    }

    return c.JSON(http.StatusOK, bundles)
}

func (h *ProductHandler) GetProductWithDetails(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	var searchIDPtr *int
	if sid := c.QueryParam("search_id"); sid != "" {
		if v, err := strconv.Atoi(sid); err == nil {
			searchIDPtr = &v
		}
	}
	data, err := h.productService.GetProductWithDetails(productID, userID, searchIDPtr)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ProductHandler) AddToWishlist(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	if err := h.productService.AddToWishlist(userID, productID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "added to wishlist"})
}

func (h *ProductHandler) RemoveFromWishlist(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	if err := h.productService.RemoveFromWishlist(userID, productID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "removed from wishlist"})
}

func (h *ProductHandler) GetWishlist(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	page := 1
	perPage := 12
	if v := c.QueryParam("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := c.QueryParam("per_page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			perPage = n
		}
	}
	res, err := h.productService.GetCustomerWishlist(userID, page, perPage)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}

func (h *ProductHandler) ReviewProduct(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	var req struct {
		Rating  float64    `json:"rating"`
		Comment *string `json:"comment"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}
	review := models.Review{CustomerID: userID, ProductID: productID, Rating: req.Rating, Comment: req.Comment}
	if err := h.productService.ReviewProduct(review); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "review saved"})
}

func (h *ProductHandler) RecordSearchQuery(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	query := c.QueryParam("query")
	if query == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "query is required"})
	}
	searchID, err := h.productService.RecordSearchQuery(userID, query)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"search_id": searchID})
}

func (h *ProductHandler) RecordSearchClick(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	searchID, err := strconv.Atoi(c.Param("search_id"))
	if err != nil || searchID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid search id"})
	}

	productID, err := strconv.Atoi(c.Param("product_id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}

	if err := h.productService.RecordSearchClick(userID, searchID, productID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "search click recorded"})
}

func (h *ProductHandler) TrackProductPageInteraction(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	productID, err := strconv.Atoi(c.Param("id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	var req struct {
		TimeSpentOnReviews *int `json:"time_spent_on_reviews"`
		TimeSpentOnImages  *int `json:"time_spent_on_images"`
		TotalTimeSpent     int  `json:"total_time_spent"`
		ImagesViewedCount  int  `json:"images_viewed_count"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}
	if req.TotalTimeSpent < 0 || req.ImagesViewedCount < 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid metrics"})
	}
	if err := h.productService.TrackProductPageInteraction(userID, productID, req.TimeSpentOnReviews, req.TimeSpentOnImages, req.TotalTimeSpent, req.ImagesViewedCount); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "interaction tracked"})
}

func (h *ProductHandler) GetSearchHistory(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	limit := 10
	if v := c.QueryParam("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	items, err := h.productService.GetCustomerSearchHistory(userID, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, items)
}
