# syntax=docker/dockerfile:1

# 1. Front: web/dist/app, embedded by web/embed.go.
FROM node:26.15.1-slim AS web
RUN npm install -g pnpm@12.30.1
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm run build

# 2. Server: one static binary with the front inside.
FROM golang:1.27.5 AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist/app ./web/dist/app
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# 3. Run.
FROM gcr.io/distroless/static:nonroot
COPY --from=server /out/server /server
ENV ADDR=:8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]
