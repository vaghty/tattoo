FROM node:24-alpine AS web
WORKDIR /web
RUN corepack enable
COPY web/package.json web/yarn.lock web/.yarnrc.yml ./
RUN yarn install --immutable
COPY web/ ./
COPY scripts/contracts.mjs /scripts/contracts.mjs
COPY api/openapi.json /api/openapi.json
RUN yarn test && yarn build && yarn verify

FROM golang:1.24.0-alpine AS api
WORKDIR /api
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN go test ./... && go vet ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
WORKDIR /app
ARG RELEASE_ID=local
LABEL org.opencontainers.image.revision=$RELEASE_ID
COPY --from=api /server ./server
COPY --from=web /web/out ./public
ENV ADDR=0.0.0.0:8080 STATIC_DIR=/app/public
USER app
EXPOSE 8080
CMD ["./server"]
