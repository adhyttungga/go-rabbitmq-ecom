package repository

const (
	createOrderQuery       = `INSERT INTO orders (customer_id, created_at, updated_at, total_amount, status) VALUES ($1 $2 $3 $4 $5) RETURNING id`
	updateOrderStatusQuery = `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`
)
