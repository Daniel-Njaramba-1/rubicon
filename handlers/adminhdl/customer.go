package adminhdl

import (
	"net/http"
	"rubicon/services/adminsvc"
	"rubicon/util/logging"
	"strconv"

	"github.com/labstack/echo/v4"
)

type CustomerHandler struct {
	customerService *adminsvc.CustomerService
}

func NewCustomerHandler(customerService *adminsvc.CustomerService) *CustomerHandler {
	return &CustomerHandler{customerService: customerService}
}

func (h *CustomerHandler) GetAllCustomers(c echo.Context) error {
	logging.Log.Channel("admin").Info("GetAllCustomers called")
	// page id from route param (fallback to 1)
	pageID, err := strconv.Atoi(c.Param("page_id"))
	if err != nil || pageID < 1 {
		pageID = 1
	}

	// per_page from query (default 12, clamp reasonable range)
	perPage := 12
	if v := c.QueryParam("per_page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			perPage = n
		}
	}

	search := c.QueryParam("search")
	sortBy := c.QueryParam("sort_by")

	// optional active filter
	var activePtr *bool
	if a := c.QueryParam("active"); a != "" {
		b, err := strconv.ParseBool(a)
		if err == nil {
			activePtr = &b
		}
	}

	page, err := h.customerService.GetAllCustomers(pageID, perPage, search, sortBy, activePtr)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Failed to fetch customers",
			"error":   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, page)
}

func (h *CustomerHandler) GetCustomerByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Invalid customer ID",
			"error":   "Customer ID must be a valid integer",
		})
	}

	customer, err := h.customerService.GetCustomerByID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Failed to fetch customer",
			"error":   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, customer)
}

func (h *CustomerHandler) UpdatePurchaseFrequencies(c echo.Context) error {
	if err := h.customerService.UpdatePurchaseFrequencies(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Failed to update purchase frequency",
			"error":   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Customer purchase frequencies updated",
	})
}

func (h *CustomerHandler) ComputeFrequencyScoresAndRanks(c echo.Context) error {
	if err := h.customerService.ComputeFrequencyScoresAndRanks(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Failed to compute frequency scores and ranks",
			"error":   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Frequency scores and ranks computed",
	})
}

func (h *CustomerHandler) ComputeCustomerRankings(c echo.Context) error {
	if err := h.customerService.ComputeCustomerRankings(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Failed to compute customer rankings",
			"error":   err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Customer rankings computed",
	})
}
