// Package products to handle Product Services
package products

// handlers.go -> Handles all TRANSPORT layer for the service.

import (
	// "encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	packingjson "github.com/patshot/go_api_prac/internal/packing_json"
)

// ProductUpdateParams :: Struct to get from the body of the post request.
type ProductUpdateParams struct {
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
}

// Handler should have Service as a dependency
type handler struct {
	service ProductService
}

// NewHandler :: Creates a new handler with an associated service.
func NewHandler(service ProductService) *handler {
	return &handler{
		service: service,
	}
}

// ListProducts :: Lists the Products
func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Printf("Something Went Wrong %s", err)
		http.Error(w, err.Error(), http.StatusNotImplemented)
		return
	}

	// Add Headers
	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)
	// json.NewEncoder(w).Encode(products)

	packingjson.PackJson(products, w, http.StatusOK)
}

// FindProducts by an Id. products/{id}
func (h *handler) FindProductsById(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	idLookUp, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		log.Printf("Error while getting or converting the id parameter: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	product, err := h.service.FindProductsById(r.Context(), idLookUp)
	if err != nil {
		log.Printf("Error while fetching data for %d. Error : %v", idLookUp, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	packingjson.PackJson(product, w, http.StatusOK)
}

// UpdateProductsNameQuantityByID :: Updates the Product Name and Quantity
func (h *handler) UpdateProductsQuantityByID(w http.ResponseWriter, r *http.Request) {
	// var tempProduct repo.UpdateProductsNameQuantityByIDParams
	// idStr := chi.URLParam(r, "id")
	// idLookUp, err := strconv.ParseInt(idStr, 10, 64)
	// if err != nil {
	// 	log.Printf("Error while getting or converting the id parameter: %v", err)
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }
	// packingjson.ReadBodyJson(r, )
	// product, err := h.service.UpdateProductsNameQuantityByID(r.Context(), idLookUp, )

	w.WriteHeader(http.StatusNotImplemented)
}
