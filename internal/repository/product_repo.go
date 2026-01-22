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
INSERT INTO products (name,description,price) VALUES ($1,$2,$3)
	RETURNING id
`
	return r.DB.QueryRow(query,
		product.Name,
		product.Description,
		product.Price,
	).Scan(&product.ID)
}
func (r *ProductRepo) FindById(id int) (*model.Product, error) {
	product := &model.Product{}
	query := `
	SELECT id, name, description, price, created_at FROM products WHERE id=$1
	`
	err := r.DB.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.CreatedAt)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *ProductRepo) Update(product *model.Product) error {
	query := `
	UPDATE products SET name=$1, description=$2, price=$3 WHERE id=$4
	`
	_, err := r.DB.Exec(query, product.Name, product.Description, product.Price, product.ID)
	return err
}

func (r *ProductRepo) Delete(id int) error {
	query := `
	DELETE FROM products WHERE id=$1
	`
	_, err := r.DB.Exec(query, id)
	return err
}

func (r *ProductRepo) Search(name string) ([]model.Product, error) {
	query := `
	SELECT id, name, description, price, created_at FROM products WHERE name ILIKE $1
	`
	rows, err := r.DB.Query(query, "%"+name+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepo) ListAll() ([]model.Product, error) {
	query := `
	SELECT id, name, description, price, created_at FROM products
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}
