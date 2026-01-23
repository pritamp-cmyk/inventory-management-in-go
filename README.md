<!-- Product Inventory Management Backend -->

This is the Go backend for the Product Inventory Management Android application.

<!-- ## Prerequisites -->
- Go 1.25.6 or later
- PostgreSQL

<!-- ## Setup -->
1. Clone the repository.
2. Create a PostgreSQL database and user as specified in `.env.example`.
3. Run the migrations for database schema in `db/init.sql`.
4. Copy `.env.example` to `.env` and update the values.
5. Run `go mod tidy` to install dependencies.

<!-- ## Running the server -->
```bash
go run cmd/server/main.go
```
<!-- 
## API Endpoints -->

<!-- ### Products -->
- `POST /products`: Create a new product.
- `GET /products`: List all products.
- `GET /products/{id}`: Get product by ID.
- `PUT /products/{id}`: Update product info.
- `DELETE /products/{id}`: Delete a product.
- `GET /products/search?name=...`: Search products by name.

<!-- ### Inventory -->
- `GET /inventory`: List all stock levels.
- `GET /inventory/{product_id}`: Get stock level for a product.
- `PUT /inventory/{product_id}`: Update stock level for a product.

<!-- ### Users -->
- `POST /users/signup`: Create a new user.
- `POST /users/login`: User login.
- `GET /users/{id}`: Get user by ID.

<!-- ### Auth -->
- `POST /auth/signup`: Create a new user.
- `POST /auth/login`: User login.
