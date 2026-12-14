package product

import (
	"context"
	"encoding/json"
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

const (
	createBody = `{"Name":"Food","Price":12.5,"Stock":3}`
	// При обновлении хендлер должен взять ID из URL, даже если в теле указан другой.
	updateBody = `{"ID":99,"Name":"Food","Price":12.5,"Stock":3}`
)

func productRequest(method, id, body string) *http.Request {
	path := "/products"
	if method == http.MethodPut || method == http.MethodDelete {
		path += "/" + id
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if id == "" {
		return req
	}

	// При прямом вызове хендлера chi не заполняет параметры маршрута.
	route := chi.NewRouteContext()
	route.URLParams.Add("id", id)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, route))
}

func checkResponse(t *testing.T, w *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	require.Equal(t, status, w.Code)
	require.JSONEq(t, want, w.Body.String())
}

func checkBadRequest(t *testing.T, w *httptest.ResponseRecorder, message string) {
	t.Helper()
	require.Equal(t, http.StatusBadRequest, w.Code)
	var response map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Equal(t, map[string]string{"error": "Bad request", "message": message}, response)
}

func TestGetAllProducts_Success(t *testing.T) {
	products := []models.Product{{ID: 7, Name: "Food", Price: 12.5, Stock: 3}}
	storage := mocks.NewProducts(t)
	storage.On("GetAllProducts", mock.Anything).
		Return(products, nil).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodGet, "", "")
	w := httptest.NewRecorder()
	handler.GetAllProducts(w, req)

	checkResponse(t, w, http.StatusOK,
		`[{"ID":7,"Name":"Food","Price":12.5,"Stock":3}]`)
}

func TestGetAllProducts_Error(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("GetAllProducts", mock.Anything).
		Return(nil, errors.New("db error")).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodGet, "", "")
	w := httptest.NewRecorder()
	handler.GetAllProducts(w, req)

	checkResponse(t, w, http.StatusInternalServerError,
		`{"error":"Internal server error","message":"Failed to retrieve products"}`)
}

func TestCreateProduct_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("CreateProduct", mock.Anything, models.Product{Name: "Food", Price: 12.5, Stock: 3}).
		Return(7, nil).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodPost, "", createBody)
	w := httptest.NewRecorder()
	handler.CreateProduct(w, req)

	checkResponse(t, w, http.StatusOK,
		`{
		  "status": "Product created successfully",
		  "id": 7,
		  "product": {
		    "ID": 7,
		    "Name": "Food",
		    "Price": 12.5,
		    "Stock": 3
		  }
		}`)
}

func TestCreateProduct_BadRequest(t *testing.T) {
	cases := []struct{ name, body, message string }{
		{"InvalidJSON", `{`, "Invalid JSON payload"},
		{"EmptyName", `{}`, "Product name is required"},
		{"NegativePrice", `{"Name":"Food","Price":-1}`, "Product price cannot be negative"},
		{"NegativeStock", `{"Name":"Food","Stock":-1}`, "Product stock cannot be negative"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			storage := mocks.NewProducts(t)
			handler := New(slog.Default(), storage)

			req := productRequest(http.MethodPost, "", tc.body)
			w := httptest.NewRecorder()
			handler.CreateProduct(w, req)

			checkBadRequest(t, w, tc.message)
		})
	}
}

func TestCreateProduct_Fail(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("CreateProduct", mock.Anything, models.Product{Name: "Food", Price: 12.5, Stock: 3}).
		Return(0, errors.New("db error")).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodPost, "", createBody)
	w := httptest.NewRecorder()
	handler.CreateProduct(w, req)

	checkResponse(t, w, http.StatusInternalServerError,
		`{"error":"Internal server error","message":"Failed to create product"}`)
}

func TestUpdateProduct_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("UpdateProduct", mock.Anything, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}).
		Return(nil).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodPut, "7", updateBody)
	w := httptest.NewRecorder()
	handler.UpdateProduct(w, req)

	checkResponse(t, w, http.StatusOK,
		`{
		  "status": "Product updated successfully",
		  "id": 7,
		  "product": {
		    "ID": 7,
		    "Name": "Food",
		    "Price": 12.5,
		    "Stock": 3
		  }
		}`)
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	cases := []struct{ name, id, body, message string }{
		{"InvalidJSON", "7", `{`, "Invalid JSON payload"},
		{"EmptyName", "7", `{}`, "Product name is required"},
		{"NegativePrice", "7", `{"Name":"Food","Price":-1}`, "Product price cannot be negative"},
		{"NegativeStock", "7", `{"Name":"Food","Stock":-1}`, "Product stock cannot be negative"},
		{"InvalidID", "abc", updateBody, "Product ID must be a number"},
		{"MissingID", "", updateBody, "Product ID is required"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			storage := mocks.NewProducts(t)
			handler := New(slog.Default(), storage)

			req := productRequest(http.MethodPut, tc.id, tc.body)
			w := httptest.NewRecorder()
			handler.UpdateProduct(w, req)

			checkBadRequest(t, w, tc.message)
		})
	}
}

func TestUpdateProduct_NotFound(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("UpdateProduct", mock.Anything, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}).
		Return(errors.New("not found")).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodPut, "7", updateBody)
	w := httptest.NewRecorder()
	handler.UpdateProduct(w, req)

	checkResponse(t, w, http.StatusNotFound,
		`{"error":"Not found","message":"Product with ID 7 does not exist","id":7}`)
}

func TestUpdateProduct_Fail(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("UpdateProduct", mock.Anything, models.Product{ID: 7, Name: "Food", Price: 12.5, Stock: 3}).
		Return(errors.New("db error")).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodPut, "7", updateBody)
	w := httptest.NewRecorder()
	handler.UpdateProduct(w, req)

	checkResponse(t, w, http.StatusInternalServerError,
		`{"error":"Internal server error","message":"Failed to update product"}`)
}

func TestDeleteProduct_Success(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("DeleteProduct", mock.Anything, 7).
		Return(nil).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodDelete, "7", "")
	w := httptest.NewRecorder()
	handler.DeleteProduct(w, req)

	checkResponse(t, w, http.StatusOK,
		`{
		  "status": "Product deleted successfully",
		  "id": 7,
		  "message": "Product with ID 7 has been deleted"
		}`)
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	cases := []struct{ name, id, message string }{
		{"MissingID", "", "Product ID is required"},
		{"InvalidID", "abc", "Product ID must be a number"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			storage := mocks.NewProducts(t)
			handler := New(slog.Default(), storage)

			req := productRequest(http.MethodDelete, tc.id, "")
			w := httptest.NewRecorder()
			handler.DeleteProduct(w, req)

			checkBadRequest(t, w, tc.message)
		})
	}
}

func TestDeleteProduct_NotFound(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("DeleteProduct", mock.Anything, 7).
		Return(errors.New("not found")).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodDelete, "7", "")
	w := httptest.NewRecorder()
	handler.DeleteProduct(w, req)

	checkResponse(t, w, http.StatusNotFound,
		`{"error":"Not found","message":"Product with ID 7 does not exist","id":7}`)
}

func TestDeleteProduct_Fail(t *testing.T) {
	storage := mocks.NewProducts(t)
	storage.On("DeleteProduct", mock.Anything, 7).
		Return(errors.New("db error")).Once()
	handler := New(slog.Default(), storage)

	req := productRequest(http.MethodDelete, "7", "")
	w := httptest.NewRecorder()
	handler.DeleteProduct(w, req)

	checkResponse(t, w, http.StatusInternalServerError,
		`{"error":"Internal server error","message":"Failed to delete product"}`)
}
