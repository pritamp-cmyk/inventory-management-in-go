package repository

import (
	"database/sql"
	"inventory-management-app/internal/model"
)

type ProductRepo struct {
	DB *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{DB: db}
}

func (r *ProductRepo) Create(product *model.Product) error {
	query := `
INSERT INTO products (name, category, description, price, supplier) VALUES ($1, $2, $3, $4, $5)
	RETURNING id
`
	return r.DB.QueryRow(query,
		product.Name,
		product.Category,
		product.Description,
		product.Price,
		product.Supplier,
	).Scan(&product.ID)
}

func (r *ProductRepo) FindById(id int) (*model.Product, error) {
	product := &model.Product{}
	query := `
	SELECT id, name, COALESCE(category, ''), description, price, COALESCE(supplier, ''), created_at FROM products WHERE id=$1
	`
	err := r.DB.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Category,
		&product.Description,
		&product.Price,
		&product.Supplier,
		&product.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *ProductRepo) Update(product *model.Product) error {
	query := `
	UPDATE products SET name=$1, category=$2, description=$3, price=$4, supplier=$5 WHERE id=$6
	`
	_, err := r.DB.Exec(query,
		product.Name,
		product.Category,
		product.Description,
		product.Price,
		product.Supplier,
		product.ID,
	)
	return err
}

func (r *ProductRepo) Delete(id int) error {
	query := `
	DELETE FROM products WHERE id=$1
	`
	_, err := r.DB.Exec(query, id)
	return err
}

func (r *ProductRepo) Search(queryStr string) ([]model.Product, error) {
	query := `
	SELECT id, name, COALESCE(category, ''), description, price, COALESCE(supplier, ''), created_at FROM products 
	WHERE name ILIKE $1 OR category ILIKE $1
	`
	rows, err := r.DB.Query(query, "%"+queryStr+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Category,
			&p.Description,
			&p.Price,
			&p.Supplier,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepo) ListAll() ([]model.Product, error) {
	query := `
	SELECT id, name, COALESCE(category, ''), description, price, COALESCE(supplier, ''), created_at FROM products
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Category,
			&p.Description,
			&p.Price,
			&p.Supplier,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}
