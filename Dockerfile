# syntax=docker/dockerfile:1

# ---- Stage 1: build the Tailwind stylesheet ----
FROM node:20-alpine AS css
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm ci || npm install
# Tailwind scans the templ views (see @source in input.css) for class names.
COPY static/css/input.css ./static/css/input.css
COPY views ./views
RUN npx tailwindcss -i ./static/css/input.css -o ./static/css/app.css --minify

# ---- Stage 2: build the Go binary ----
FROM golang:1.26-alpine AS build
RUN apk add --no-cache git
WORKDIR /src
# templ CLI, pinned to match the module dependency.
RUN go install github.com/a-h/templ/cmd/templ@v0.3.1118
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Bring in the compiled CSS so it gets embedded.
COPY --from=css /app/static/css/app.css ./static/css/app.css
RUN templ generate
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /arcade ./cmd/server

# ---- Stage 3: minimal runtime ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /arcade /arcade
ENV PORT=8080 \
    APP_ENV=production
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/arcade"]
