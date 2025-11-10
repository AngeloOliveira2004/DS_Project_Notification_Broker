FROM postgres:18

# Copy schema into container
#COPY schema.sql /docker-entrypoint-initdb.d/schema.sql

# Custom entrypoint script to ensure schema.sql is applied
#COPY init.sh /docker-entrypoint-initdb.d/init.sh
#RUN chmod +x /docker-entrypoint-initdb.d/init.sh