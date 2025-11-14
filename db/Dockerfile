FROM postgres:18

# Copy schema into container
COPY schema.sql /docker-entrypoint-initdb.d/schema.sql

EXPOSE 8080