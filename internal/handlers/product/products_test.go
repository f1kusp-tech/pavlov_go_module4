package product

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-pet-shop/internal/handlers/product/mocks"
	"go-pet-shop/internal/models"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func checkResponse(t *testing.T, handler http.HandlerFunc, method, id, body string, status int, want string) {
	t.Helper()
	path := "/products"
	if method == http.MethodPut || method == http.MethodDelete {
		path += "/" + id
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if id != "" {
		route := chi.NewRouteContext()
		route.URLParams.Add("id", id)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, route))
	}
	w := httptest.NewRecorder()
	handler(w, req)
	require.Equal(t, status, w.Code)
	require.JSONEq(t, want, w.Body.String())
}

func TestGetAllProducts_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("GetAllProducts", mock.Anything).Return([]models.Product{{ID: 7, Name: "Food", Price: 12.5, Stock: 3}}, nil).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.GetAllProducts, http.MethodGet, "", ``, http.StatusOK, `[{"ID":7,"Name":"Food","Price":12.5,"Stock":3}]`)

}

func TestGetAllProducts_Error(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("GetAllProducts", mock.Anything).Return(nil, errors.New("db error")).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.GetAllProducts, http.MethodGet, "", ``, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to retrieve products"}`)

}

func TestCreateProduct_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("CreateProduct", mock.Anything, models.Product{Name: "Food", Price: 12.5, Stock: 3}).Return(7, nil).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Price":12.5,"Stock":3}`, http.StatusOK, `{"status":"Product created successfully","id":7,"product":{"ID":7,"Name":"Food","Price":12.5,"Stock":3}}`)

}

func TestCreateProduct_BadRequest(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{`, http.StatusBadRequest, `{"error":"Bad request","message":"Invalid JSON payload"}`)

}

func TestCreateProduct_EmptyName(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product name is required"}`)

}

func TestCreateProduct_NegativePrice(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Price":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product price cannot be negative"}`)

}

func TestCreateProduct_NegativeStock(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Stock":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product stock cannot be negative"}`)

}

func TestCreateProduct_Fail(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("CreateProduct", mock.Anything, models.Product{Name: "Food", Price: 12.5, Stock: 3}).Return(0, errors.New("db error")).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Price":12.5,"Stock":3}`, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to create product"}`)

}

func TestUpdateProduct_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("UpdateProduct", mock.Anything, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}).Return(nil).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusOK, `{"status":"Product updated successfully","id":7,"product":{"ID":7,"Name":"Food","Price":12.5,"Stock":3}}`)

}

func TestUpdateProduct_BadRequest(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{`, http.StatusBadRequest, `{"error":"Bad request","message":"Invalid JSON payload"}`)

}

func TestUpdateProduct_EmptyName(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product name is required"}`)

}

func TestUpdateProduct_NegativePrice(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"Name":"Food","Price":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product price cannot be negative"}`)

}

func TestUpdateProduct_NegativeStock(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"Name":"Food","Stock":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product stock cannot be negative"}`)

}

func TestUpdateProduct_InvalidID(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "abc", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID must be a number"}`)

}

func TestUpdateProduct_NotFound(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("UpdateProduct", mock.Anything, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}).Return(errors.New("not found")).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusNotFound, `{"error":"Not found","message":"Product with ID 7 does not exist","id":7}`)

}

func TestUpdateProduct_MissingID(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID is required"}`)

}

func TestUpdateProduct_Fail(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("UpdateProduct", mock.Anything, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}).Return(errors.New("db error")).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to update product"}`)

}

func TestDeleteProduct_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("DeleteProduct", mock.Anything, 7).Return(nil).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "7", ``, http.StatusOK, `{"status":"Product deleted successfully","id":7,"message":"Product with ID 7 has been deleted"}`)

}

func TestDeleteProduct_BadRequest(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "", ``, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID is required"}`)

}

func TestDeleteProduct_InvalidID(t *testing.T) {
	storage := mocks.NewProducts(t)

	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "abc", ``, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID must be a number"}`)

}

func TestDeleteProduct_NotFound(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("DeleteProduct", mock.Anything, 7).Return(errors.New("not found")).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "7", ``, http.StatusNotFound, `{"error":"Not found","message":"Product with ID 7 does not exist","id":7}`)

}

func TestDeleteProduct_Fail(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("DeleteProduct", mock.Anything, 7).Return(errors.New("db error")).Once()
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "7", ``, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to delete product"}`)

}
