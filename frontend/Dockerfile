# Stage 1: Build
FROM node:20-alpine AS build

WORKDIR /app

# Copy package files from frontend folder
COPY package*.json ./
RUN npm install

# Copy all frontend source code
COPY . .
RUN npm run build

# Stage 2: Nginx serve
FROM nginx:alpine

# Copy built assets
COPY --from=build /app/dist /usr/share/nginx/html

# Copy nginx template & startup script
COPY nginx.conf.template /etc/nginx/nginx.conf.template
COPY run_nginx.sh /run_nginx.sh

# Make start script executable
RUN chmod +x /run_nginx.sh

# Expose port 80 (Cloud Run will inject $PORT automatically)
EXPOSE 8080

# Start Nginx
CMD ["/run_nginx.sh"]
