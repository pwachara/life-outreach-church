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

# Copy the server module (go.mod, go.sum, go.work, cmd/, hooks, image code).
COPY server/ ./

RUN go build -trimpath -ldflags="-s -w" -o /out/pocketbase ./cmd/pocketbase


# ---------- Stage 3: runtime image ----------
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /pb

COPY --from=backend /out/pocketbase /pb/pocketbase
COPY --from=frontend /app/build /pb/pb_public
COPY pb_migrations /pb/pb_migrations

# Database and uploaded images live on a Fly volume at /pb/pb_data.
EXPOSE 8080

CMD ["/pb/pocketbase", "serve", "--http=0.0.0.0:8080"]
