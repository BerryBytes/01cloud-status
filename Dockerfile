FROM node:20-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend ./
RUN npm run build

FROM golang:1.27.5-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o main main.go

FROM alpine:3.20 AS final
LABEL maintainer="01cloudcommunity@berrybytes.com"
WORKDIR /app
RUN touch .env
COPY --from=backend-builder /app/main ./main
COPY --from=backend-builder /app/frontend/dist ./frontend/dist
RUN addgroup -S app && adduser -S app -G app && chown -R app:app /app
USER app
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD sh -c 'wget -q --spider http://127.0.0.1:8080/ || exit 1'
CMD ["/app/main"]
