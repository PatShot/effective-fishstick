package orders

import (
	"log"
	"net/http"

	packingjson "github.com/patshot/go_api_prac/internal/packing_json"
)

type handler struct {
	service OrderService
}

func NewHandler(service OrderService) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var tempOrder createOrderParams
	if err := packingjson.ReadBodyJson(r, &tempOrder); err != nil {
		log.Printf("Error while reading the body: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createdOrder, err := h.service.PlaceOrder(r.Context(), tempOrder)
	if err != nil {
		log.Printf("Error while creating the order: %v", err)

		if err == ErrProductNotFound {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	packingjson.PackJson(createdOrder, w, http.StatusCreated)
}

func (h *handler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	// Try to implement Authentication for this.
	// Only User with Admin role should be able to access this.
	orders, err := h.service.GetAllOrders(r.Context())
	if err != nil {
		log.Printf("Error while getting all orders: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	packingjson.PackJson(orders, w, http.StatusOK)
}
