package routers

import (
	controllers "SliceServer/Controllers"
	"fmt"
	"net/http"
)

func OrderRouter() {
	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == "GET" {
			controllers.GetAllOrders(w, r)
			return
		}

		if r.Method == "POST" {
			controllers.CreateOrder(w, r)
			return
		}

		fmt.Println("Invalid Method")
	})

	http.HandleFunc("/orders/user/", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == "GET" {
			controllers.GetOrdersByUserID(w, r)
			return
		}

		http.Error(w, "Invalid Method", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			controllers.GetOrderByID(w, r)
		case "PUT":
			controllers.UpdateOrderByID(w, r)
		case "DELETE":
			controllers.DeleteOrderByID(w, r)
		default:
			fmt.Println("Invalid Method")
			http.Error(w, "Invalid Method", http.StatusMethodNotAllowed)
		}

	})
}
