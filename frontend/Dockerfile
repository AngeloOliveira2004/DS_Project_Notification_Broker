# Stage 1: Build
FROM node:18-alpine AS build

WORKDIR /app

# Copy package files from frontend folder
COPY ./frontend/package*.json ./
RUN npm install

# Copy all frontend source code
COPY ./frontend ./

# Build the app for production
RUN npm run build

# Stage 2: Nginx serve
FROM nginx:alpine

# Copy built assets
COPY --from=build /app/dist /usr/share/nginx/html

# Copy custom nginx config
COPY ./frontend/nginx.conf /etc/nginx/conf.d/default.conf

# Expose port 80 (Cloud Run will inject $PORT automatically)
EXPOSE 8080

# Start Nginx
CMD ["sh", "-c", "echo '🚀 Starting Frontend at $(date)' && nginx -g 'daemon off;'"]
