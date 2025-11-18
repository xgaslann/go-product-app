#!/bin/bash

docker stop postgres-test > /dev/null 2>&1
docker rm postgres-test > /dev/null 2>&1

docker run --name postgres-test -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=3akqrtww -p 6432:5432 -d postgres:latest
echo "Postgresql test database is running on port 6432"

echo "Waiting for Postgresql to initialize about 10 seconds..."
sleep 10

docker exec -it postgres-test psql -U postgres -d postgres -c "CREATE DATABASE product_app_db;"
echo "Database 'product_app_db' created."
sleep 3

docker exec -it postgres-test psql -U postgres -d product_app_db -c "
CREATE TABLE IF NOT EXISTS products
(
id BIGSERIAL NOT NULL PRIMARY KEY,
name VARCHAR(255) NOT NULL,
price DOUBLE PRECISION NOT NULL,
discount DOUBLE PRECISION,
store VARCHAR(255) NOT NULL,
created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
"
sleep 3
echo "Table 'products' created in database 'product_app_db'."