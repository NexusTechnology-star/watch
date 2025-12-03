FROM quay.io/keycloak/keycloak:26.0

WORKDIR /opt/keycloak

# Enable health + metrics
ENV KC_HEALTH_ENABLED=true
ENV KC_METRICS_ENABLED=true

# Database settings (Postgres)
ENV KC_DB=postgres

# Copy custom Keywind theme
COPY themes/keywind /opt/keycloak/themes/keywind

# Build optimized Keycloak distribution (required after adding theme)
RUN /opt/keycloak/bin/kc.sh build

EXPOSE 8080

# Start Keycloak with dev mode (for local development)
CMD ["/opt/keycloak/bin/kc.sh", "start-dev", "--import-realm"]
