package controllers

import (
	models "SliceServer/Models"
	services "SliceServer/Services"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	json.NewDecoder(r.Body).Decode(&order)

	if !services.UserExistsById(order.UserID) {
		http.Error(w, "User Not Found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"Message":  "Order created successfully.",
		"Order ID": services.CreateOrder(order),
	})
}

func GetAllOrders(res http.ResponseWriter, req *http.Request) {
	json.NewEncoder(res).Encode(services.GetAllOrders())
}

func GetOrderByID(res http.ResponseWriter, req *http.Request) {

	// lấy id từ URL
	idStr := strings.TrimPrefix(req.URL.Path, "/orders/")

	// convert string -> int64 vì order id là INT trong MySQL
	id, _ := strconv.ParseInt(idStr, 10, 64)

	order := services.GetOrderByID(id)

	json.NewEncoder(res).Encode(order)
}

func UpdateOrderByID(res http.ResponseWriter, req *http.Request) {

	idStr := strings.TrimPrefix(req.URL.Path, "/orders/")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	var update models.Order
	json.NewDecoder(req.Body).Decode(&update)

	services.UpdateOrderByID(id, update)

	json.NewEncoder(res).Encode(map[string]string{
		"Message": "Order updated successfully",
	})
}

func DeleteOrderByID(res http.ResponseWriter, req *http.Request) {

	idStr := strings.TrimPrefix(req.URL.Path, "/orders/")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	services.DeletedOrderByID(id)

	json.NewEncoder(res).Encode(map[string]string{
		"Message": "Deleted order with id: " + idStr + " success!",
	})
}

func GetOrdersByUserID(res http.ResponseWriter, req *http.Request) {
	userID := strings.TrimPrefix(req.URL.Path, "/orders/user/")

	orders := services.GetOrderByUserID(userID)

	json.NewEncoder(res).Encode(orders)
}