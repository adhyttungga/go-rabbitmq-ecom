# !/bin/bash

# wait for postgres connection
wait-for "ecom-postgres:5432" -- "$@"

# Run the app
./main