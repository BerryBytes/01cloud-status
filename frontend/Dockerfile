FROM node:20-alpine as base
WORKDIR /app
COPY . .
RUN npm ci
RUN npm run build

FROM nginxinc/nginx-unprivileged:stable-alpine
COPY --from=base /app/dist/ /usr/share/nginx/html/
USER 101
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD sh -c 'wget -q --spider http://127.0.0.1:8080/ || exit 1'


