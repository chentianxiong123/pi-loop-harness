# React build stage
FROM node:22-alpine AS frontend
WORKDIR /src
COPY frontend ./frontend
COPY infra/web/public ./infra/web/public
RUN corepack enable && pnpm --dir frontend install --frozen-lockfile --ignore-scripts && pnpm --dir frontend build

# Go build stage
FROM golang:1.26-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/infra/web/public/build ./infra/web/public/build
RUN CGO_ENABLED=0 go build -o /out/harnessd ./glue/assembly

# Development/runtime image
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend /out/harnessd ./harnessd
ENV HARNESSD_ADDR=:8100
EXPOSE 8100
CMD ["./harnessd"]
