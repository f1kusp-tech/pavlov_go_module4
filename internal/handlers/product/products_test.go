package product

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-pet-shop/internal/models"

	"github.com/go-chi/chi"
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
	calls := 0
	storage := &ProductsMock{GetAllProductsFunc: func(_ context.Context) ([]models.Product, error) {
		calls++

		return []models.Product{{ID: 7, Name: "Food", Price: 12.5, Stock: 3}}, nil
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.GetAllProducts, http.MethodGet, "", ``, http.StatusOK, `[{"ID":7,"Name":"Food","Price":12.5,"Stock":3}]`)
	require.Equal(t, 1, calls)
}

func TestGetAllProducts_Error(t *testing.T) {
	calls := 0
	storage := &ProductsMock{GetAllProductsFunc: func(_ context.Context) ([]models.Product, error) {
		calls++

		return nil, errors.New("db error")
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.GetAllProducts, http.MethodGet, "", ``, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to retrieve products"}`)
	require.Equal(t, 1, calls)
}

func TestCreateProduct_Success(t *testing.T) {
	calls := 0
	storage := &ProductsMock{CreateProductFunc: func(_ context.Context, got models.Product) (int, error) {
		calls++
		require.Equal(t, models.Product{Name: "Food", Price: 12.5, Stock: 3}, got)
		return 7, nil
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Price":12.5,"Stock":3}`, http.StatusOK, `{"status":"Product created successfully","id":7,"product":{"ID":7,"Name":"Food","Price":12.5,"Stock":3}}`)
	require.Equal(t, 1, calls)
}

func TestCreateProduct_BadRequest(t *testing.T) {
	storage := &ProductsMock{CreateProductFunc: func(context.Context, models.Product) (int, error) { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{`, http.StatusBadRequest, `{"error":"Bad request","message":"Invalid JSON payload"}`)

}

func TestCreateProduct_EmptyName(t *testing.T) {
	storage := &ProductsMock{CreateProductFunc: func(context.Context, models.Product) (int, error) { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product name is required"}`)

}

func TestCreateProduct_NegativePrice(t *testing.T) {
	storage := &ProductsMock{CreateProductFunc: func(context.Context, models.Product) (int, error) { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Price":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product price cannot be negative"}`)

}

func TestCreateProduct_NegativeStock(t *testing.T) {
	storage := &ProductsMock{CreateProductFunc: func(context.Context, models.Product) (int, error) { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Stock":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product stock cannot be negative"}`)

}

func TestCreateProduct_Fail(t *testing.T) {
	calls := 0
	storage := &ProductsMock{CreateProductFunc: func(_ context.Context, got models.Product) (int, error) {
		calls++
		require.Equal(t, models.Product{Name: "Food", Price: 12.5, Stock: 3}, got)
		return 0, errors.New("db error")
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.CreateProduct, http.MethodPost, "", `{"Name":"Food","Price":12.5,"Stock":3}`, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to create product"}`)
	require.Equal(t, 1, calls)
}

func TestUpdateProduct_Success(t *testing.T) {
	calls := 0
	storage := &ProductsMock{UpdateProductFunc: func(_ context.Context, got models.Product) error {
		calls++
		require.Equal(t, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}, got)
		return nil
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusOK, `{"status":"Product updated successfully","id":7,"product":{"ID":7,"Name":"Food","Price":12.5,"Stock":3}}`)
	require.Equal(t, 1, calls)
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	storage := &ProductsMock{UpdateProductFunc: func(context.Context, models.Product) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{`, http.StatusBadRequest, `{"error":"Bad request","message":"Invalid JSON payload"}`)

}

func TestUpdateProduct_EmptyName(t *testing.T) {
	storage := &ProductsMock{UpdateProductFunc: func(context.Context, models.Product) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product name is required"}`)

}

func TestUpdateProduct_NegativePrice(t *testing.T) {
	storage := &ProductsMock{UpdateProductFunc: func(context.Context, models.Product) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"Name":"Food","Price":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product price cannot be negative"}`)

}

func TestUpdateProduct_NegativeStock(t *testing.T) {
	storage := &ProductsMock{UpdateProductFunc: func(context.Context, models.Product) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"Name":"Food","Stock":-1}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product stock cannot be negative"}`)

}

func TestUpdateProduct_InvalidID(t *testing.T) {
	storage := &ProductsMock{UpdateProductFunc: func(context.Context, models.Product) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "abc", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID must be a number"}`)

}

func TestUpdateProduct_NotFound(t *testing.T) {
	calls := 0
	storage := &ProductsMock{UpdateProductFunc: func(_ context.Context, got models.Product) error {
		calls++
		require.Equal(t, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}, got)
		return errors.New("not found")
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusNotFound, `{"error":"Not found","message":"Product with ID 7 does not exist","id":7}`)
	require.Equal(t, 1, calls)
}

func TestUpdateProduct_MissingID(t *testing.T) {
	storage := &ProductsMock{UpdateProductFunc: func(context.Context, models.Product) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID is required"}`)

}

func TestUpdateProduct_Fail(t *testing.T) {
	calls := 0
	storage := &ProductsMock{UpdateProductFunc: func(_ context.Context, got models.Product) error {
		calls++
		require.Equal(t, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}, got)
		return errors.New("db error")
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.UpdateProduct, http.MethodPut, "7", `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to update product"}`)
	require.Equal(t, 1, calls)
}

func TestDeleteProduct_Success(t *testing.T) {
	calls := 0
	storage := &ProductsMock{DeleteProductFunc: func(_ context.Context, got int) error {
		calls++
		require.Equal(t, 7, got)
		return nil
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "7", ``, http.StatusOK, `{"status":"Product deleted successfully","id":7,"message":"Product with ID 7 has been deleted"}`)
	require.Equal(t, 1, calls)
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	storage := &ProductsMock{DeleteProductFunc: func(context.Context, int) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "", ``, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID is required"}`)

}

func TestDeleteProduct_InvalidID(t *testing.T) {
	storage := &ProductsMock{DeleteProductFunc: func(context.Context, int) error { panic("unexpected storage call") }}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "abc", ``, http.StatusBadRequest, `{"error":"Bad request","message":"Product ID must be a number"}`)

}

func TestDeleteProduct_NotFound(t *testing.T) {
	calls := 0
	storage := &ProductsMock{DeleteProductFunc: func(_ context.Context, got int) error {
		calls++
		require.Equal(t, 7, got)
		return errors.New("not found")
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "7", ``, http.StatusNotFound, `{"error":"Not found","message":"Product with ID 7 does not exist","id":7}`)
	require.Equal(t, 1, calls)
}

func TestDeleteProduct_Fail(t *testing.T) {
	calls := 0
	storage := &ProductsMock{DeleteProductFunc: func(_ context.Context, got int) error {
		calls++
		require.Equal(t, 7, got)
		return errors.New("db error")
	}}
	handler := New(slog.Default(), storage)
	checkResponse(t, handler.DeleteProduct, http.MethodDelete, "7", ``, http.StatusInternalServerError, `{"error":"Internal server error","message":"Failed to delete product"}`)
	require.Equal(t, 1, calls)
}
