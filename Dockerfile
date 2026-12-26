# syntax=docker/dockerfile:1

# ---------- Stage 1: build the SvelteKit website (static files) ----------
FROM node:24-alpine AS frontend
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

# The public base URL is baked into the static site at build time.
# Set it in fly.toml under [build.args] to match your Fly app URL.
ARG PUBLIC_BASE_URL=https://life-outreach-church.fly.dev
ENV PUBLIC_BASE_URL=$PUBLIC_BASE_URL

RUN npm run build


# ---------- Stage 2: build the custom PocketBase server ----------
FROM golang:1.27-alpine AS backend
ENV CGO_ENABLED=0
WORKDIR /src/server

# Copy the flat Go server module (go.mod, go.sum, go.work, main.go, image code).
COPY server/ ./

RUN go build -trimpath -ldflags="-s -w" -o /out/pocketbase .


# ---------- Stage 3: runtime image ----------
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata

# Runtime layout:
#   /pb/pocketbase      custom server binary
#   /pb/pb_public       SvelteKit static site
#   /pb/pb_migrations   schema migrations from the project root
#   /pb/pb_data         database and uploads (Fly volume)
WORKDIR /pb

COPY --from=backend /out/pocketbase /pb/pocketbase
COPY --from=frontend /app/build /pb/pb_public
COPY pb_migrations /pb/pb_migrations

# The server reads ./pb_data and ./pb_migrations from the working directory.
# The Fly volume from fly.toml mounts at /pb/pb_data.
EXPOSE 8080

CMD ["/pb/pocketbase", "serve", "--http=0.0.0.0:8080"]
