package products

import (
	"log"
	"net/http"
	"strconv"

	"github.com/sahil7194/ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	products, err := h.service.ListProducts(r.Context())

	if err != nil {
		log.Println(err)

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)

}

func (h *handler) GetProductById(w http.ResponseWriter, r *http.Request) {

	str := r.PathValue("id")

	id, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		log.Printf("Parsing error for path segment '%s': %v", str, err)
		http.Error(w, "Invalid ID format in URL path", http.StatusBadRequest)
		return
	}

	products, err := h.service.FindProductById(r.Context(), id)

	if err != nil {
		log.Println(err)

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)

}
