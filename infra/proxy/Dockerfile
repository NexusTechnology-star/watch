FROM nginx:stable-alpine

# Remove default nginx conf (force remove)
RUN rm -f /etc/nginx/conf.d/default.conf

# Copy your config to main config
COPY nginx.conf /etc/nginx/nginx.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
