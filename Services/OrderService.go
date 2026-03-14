package services

import (
	configs "SliceServer/Configs"
	models "SliceServer/Models"
)

// Exec dùng cho INSERT / UPDATE / DELETE
func CreateOrder(order models.Order) int64 {
	result, _ := configs.MySQLDB.Exec(
		"INSERT INTO orders (user_id,product_name,quantity,price) VALUES (?,?,?,?)",
		order.UserID,
		order.ProductName,
		order.Quantity,
		order.Price,
	)

	id, _ := result.LastInsertId()

	return id
}

func GetAllOrders() []models.Order {
	rows, _ := configs.MySQLDB.Query(
		"SELECT id,user_id,product_name,quantity,price,created_at FROM orders",
	)

	defer rows.Close()

	var orders []models.Order
	for rows.Next() {

		var order models.Order
		rows.Scan(
			&order.ID,
			&order.UserID,
			&order.ProductName,
			&order.Quantity,
			&order.Price,
			&order.CreatedAt,
		)
		orders = append(orders, order)
	}

	return orders
}

func GetOrderByID(id int64) models.Order {

	var order models.Order

	configs.MySQLDB.QueryRow(
		"SELECT id,user_id,product_name,quantity,price,created_at FROM orders WHERE id=?",
		id,
	).Scan(
		&order.ID,
		&order.UserID,
		&order.ProductName,
		&order.Quantity,
		&order.Price,
		&order.CreatedAt,
	)

	return order
}

func GetOrderByUserID(userID string) []models.Order {

	rows, _ := configs.MySQLDB.Query(
		"SELECT id,user_id,product_name,quantity,price,created_at FROM orders WHERE user_id=?",
		userID,
	)

	defer rows.Close()

	var orders []models.Order

	for rows.Next() {

		var order models.Order

		rows.Scan(
			&order.ID,
			&order.UserID,
			&order.ProductName,
			&order.Quantity,
			&order.Price,
			&order.CreatedAt,
		)

		orders = append(orders, order)
	}

	return orders
}

func UpdateOrderByID(id int64, order models.Order) {
	configs.MySQLDB.Exec(
		"UPDATE orders SET product_name=?, quantity=?, price=? WHERE id=?",
		order.ProductName,
		order.Quantity,
		order.Price,
		id,
	)
}

func DeletedOrderByID(id int64) {
	configs.MySQLDB.Exec(
		"DELETE FROM orders WHERE id=?",
		id,
	)
}
