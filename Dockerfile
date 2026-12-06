# 1. Use the official Golang image to create a build artifact.
# ===============================================================
# This is based on Debian and sets the GOPATH to /go.
# https://hub.docker.com/_/golang
FROM golang:1.27 AS builder

# Create and change to the app directory.
WORKDIR /app

# 2. Retrieve application dependencies using go modules.
# ===============================================================
# Allows container builds to reuse downloaded dependencies.
COPY go.* ./
RUN go mod download

# Copy local code to the container image.
COPY . ./

# 3. Build the binary.
# ===============================================================
# -mod=readonly ensures immutable go.mod and go.sum in container builds.
# Deployment identity is injected via -ldflags so /api/health can report
# which build is live. Pass APP_VERSION, GIT_COMMIT and BUILD_TIME as
# build args (e.g. from CI/Dokploy); defaults keep local builds working.
# RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -v -o server

ARG APP_VERSION=dev
ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux go build -v \
    -ldflags "-X project/internal/buildinfo.Version=${APP_VERSION} -X project/internal/buildinfo.Commit=${GIT_COMMIT} -X project/internal/buildinfo.BuildTime=${BUILD_TIME}" \
    -o server ./cmd/server

# 4. Use the official Alpine image for a lean production container.
# ===============================================================
# https://hub.docker.com/_/alpine
# https://docs.docker.com/develop/develop-images/multistage-build/#use-multi-stage-builds
FROM alpine:3
RUN apk add --no-cache ca-certificates
RUN apk add --no-cache tzdata
ENV TZ="UTC"

# Alternative using Debian Slim
# =============================================================== 
# FROM debian:buster-slim
# RUN set -x && apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y \
#     ca-certificates && \
#     rm -rf /var/lib/apt/lists/*

# 5. Copy the binary to the production image from the builder stage.
# ===============================================================
COPY --from=builder /app/server /server

# COPY --from=builder /app/views /views

# Run the web service on container startup.
CMD ["/server"]
