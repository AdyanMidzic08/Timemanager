# 1) Build the Vue app into static files
FROM node:24-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2) Build a static Go binary (CGO off = no C libraries needed at runtime)
FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /issuetime .

# 3) Tiny runtime image: just the binary, the static files and CA certs for HTTPS to GitHub
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend /issuetime ./issuetime
COPY --from=frontend /src/dist ./static
EXPOSE 8080
CMD ["./issuetime"]
