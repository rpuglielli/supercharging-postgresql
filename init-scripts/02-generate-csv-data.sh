#!/bin/bash
set -e

# This script generates sample CSV data for testing the COPY command

# Create directory for CSV files
mkdir -p /tmp/postgres_test_data

# Generate products CSV file
echo "Generating products.csv for COPY command testing..."
cat > /tmp/postgres_test_data/products.csv << EOF
name,category,price,description
"Smartphone X","Electronics",699.99,"Latest smartphone with advanced features"
"Laptop Pro","Electronics",1299.99,"Professional laptop with high performance"
"Wireless Headphones","Electronics",149.99,"Noise cancelling wireless headphones"
"Smart Watch","Electronics",249.99,"Fitness tracking smart watch"
"Coffee Maker","Home",89.99,"Programmable coffee maker"
"Blender","Home",59.99,"High-speed blender for smoothies"
"Toaster","Home",29.99,"2-slice toaster with multiple settings"
"Vacuum Cleaner","Home",199.99,"Cordless vacuum with strong suction"
"Mystery Novel","Books",12.99,"Bestselling mystery novel"
"Cookbook","Books",24.99,"Collection of gourmet recipes"
"Science Fiction","Books",14.99,"Award-winning sci-fi novel"
"Biography","Books",19.99,"Biography of a famous scientist"
"Running Shoes","Sports",89.99,"Lightweight running shoes"
"Yoga Mat","Sports",29.99,"Non-slip yoga mat"
"Dumbbells","Sports",49.99,"Set of adjustable dumbbells"
"Tennis Racket","Sports",79.99,"Professional tennis racket"
"T-shirt","Clothing",19.99,"Cotton t-shirt in various colors"
"Jeans","Clothing",49.99,"Classic fit jeans"
"Sweater","Clothing",39.99,"Warm winter sweater"
"Jacket","Clothing",89.99,"Waterproof outdoor jacket"
EOF

# Generate a larger dataset for benchmarking
echo "Generating benchmark_data.csv for performance testing..."
echo "data" > /tmp/postgres_test_data/benchmark_data.csv
for i in {1..100000}; do
  echo "test_data_$i" >> /tmp/postgres_test_data/benchmark_data.csv
done

echo "CSV files generated successfully in /tmp/postgres_test_data/"

# Copy to PostgreSQL container
echo "These files will be available to the PostgreSQL container at /docker-entrypoint-initdb.d/"