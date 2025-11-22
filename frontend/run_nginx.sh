#!/usr/bin/env sh

# Replace ${PORT} in the nginx template
envsubst '${PORT}' < /etc/nginx/nginx.conf.template > /etc/nginx/conf.d/default.conf

echo "🔧 Nginx config generated with PORT=${PORT}"
echo "🚀 Starting Nginx..."

nginx -g "daemon off;"