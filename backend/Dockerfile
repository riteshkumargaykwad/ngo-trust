# syntax=docker/dockerfile:1
# --- build ---
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Migrations are embedded in the binary (backend/migrations/embed.go).
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
# An empty upload directory that the non-root user will own in the final image
RUN mkdir -p /out/uploads

# --- run ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
# Created here (not at run time) so a named volume mounted on /uploads is writable by the nonroot user
COPY --from=build --chown=nonroot:nonroot /out/uploads /uploads
ENV PORT=8080 UPLOAD_DIR=/uploads
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
