package customerhdl

import (
	"net/http"
	"rubicon/services/customersvc"
	"strconv"

	"github.com/labstack/echo/v4"
)

type OrderHandler struct {
	orderService *customersvc.OrderService
}

func NewOrderHandler(orderService *customersvc.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) GetCart(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	cart, err := h.orderService.GetCart(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, cart)
}

func (h *OrderHandler) AddItemToCart(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	productID, err := strconv.Atoi(c.Param("product_id"))
	if err != nil || productID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	quantity := 1
	if q := c.QueryParam("quantity"); q != "" {
		if v, err := strconv.Atoi(q); err == nil && v > 0 {
			quantity = v
		}
	}
	if err := h.orderService.AddItemToCart(userID, productID, quantity); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "item added"})
}

func (h *OrderHandler) AddBundleToCart(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	bundleID, err := strconv.Atoi(c.Param("bundle_id"))
	if err != nil || bundleID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid bundle id"})
	}
	if err := h.orderService.AddBundleToCart(userID, bundleID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "bundle added"})
}

func (h *OrderHandler) RemoveItemFromCart(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	itemID, err := strconv.Atoi(c.Param("cart_item_id"))
	if err != nil || itemID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid cart item id"})
	}
	if err := h.orderService.RemoveItemFromCart(userID, itemID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "item removed"})
}

func (h *OrderHandler) RemoveBundleFromCart(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	bundleID, err := strconv.Atoi(c.Param("bundle_id"))
	if err != nil || bundleID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid bundle id"})
	}
	if err := h.orderService.RemoveBundleFromCart(userID, bundleID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "bundle removed"})
}

func (h *OrderHandler) ClearCart(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	if err := h.orderService.ClearCart(userID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "cart cleared"})
}

func (h *OrderHandler) GenerateOrder(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	if err := h.orderService.GenerateOrder(userID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "order created"})
}

func (h *OrderHandler) GetOrder(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	orderID, err := strconv.Atoi(c.Param("order_id"))
	if err != nil || orderID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid order id"})
	}
	order, err := h.orderService.GetOrder(userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) Pay(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	orderID, err := strconv.Atoi(c.Param("order_id"))
	if err != nil || orderID <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid order id"})
	}
	var req struct {
		PaymentMethod string `json:"payment_method"`
		TransactionID string `json:"transaction_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}
	if req.PaymentMethod == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "payment_method required"})
	}
	if err := h.orderService.Pay(userID, orderID, req.PaymentMethod, req.TransactionID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "payment completed"})
}

func (h *OrderHandler) GetReceipts(c echo.Context) error {
	userID, ok := c.Get("userID").(int)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	limit := 20
	if v := c.QueryParam("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	offset := 0
	if v := c.QueryParam("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	receipts, err := h.orderService.GetReceipts(userID, limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, receipts)
}
