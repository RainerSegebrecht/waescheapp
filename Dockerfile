# ---- Stage 1: Build React Frontend ----
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# ---- Stage 2: Build Go Backend ----
FROM golang:1.25-alpine AS backend-builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# Copy built frontend into static dir
COPY --from=frontend-builder /app/frontend/dist ./static
RUN CGO_ENABLED=1 GOOS=linux go build -o /app/server ./cmd/server

# ---- Stage 3: Final minimal image ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /app/server ./server
COPY --from=backend-builder /app/backend/static ./static

VOLUME ["/data"]
EXPOSE 8080

ENV DATA_DIR=/data \
    PORT=8080

ENTRYPOINT ["./server"]
