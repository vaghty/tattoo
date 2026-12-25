ARG REGISTRY_PREFIX=
FROM ${REGISTRY_PREFIX}node:24.22.0-alpine@sha256:44fce696f38ba8c987c4db89954051000bbd05ffd8d8659ba15ed4a8602e937f AS web-toolchain
WORKDIR /web
# Yarn is the only package manager used by this stage. Remove unused npm/npx and
# their affected dependency tree after Corepack installs the Yarn shims.
RUN apk upgrade --no-cache && corepack enable && rm -rf /usr/local/lib/node_modules/npm /usr/local/bin/npm /usr/local/bin/npx

FROM web-toolchain AS web
COPY web/package.json web/yarn.lock web/.yarnrc.yml ./
RUN yarn install --immutable
COPY web/ ./
COPY scripts/contracts.mjs /scripts/contracts.mjs
COPY api/openapi.json /api/openapi.json
RUN yarn test && yarn build && yarn verify

FROM ${REGISTRY_PREFIX}golang:1.26.11-alpine3.23@sha256:23f198931d4bd83b4f5a613bd75656257ae8bf832dcbc2db80e1050b5219ca2a AS api-toolchain
RUN apk upgrade --no-cache

FROM api-toolchain AS api
WORKDIR /api
ARG GOPROXY=https://proxy.golang.org
ENV GOPROXY=$GOPROXY
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
COPY admin/docs/openapi.json /admin/docs/openapi.json
RUN go test ./... && go vet ./... && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server .

FROM ${REGISTRY_PREFIX}alpine:3.23@sha256:85fe1e81d6758c208f3e1eed4338a1997e19d4be002d4dd32d3100c9a8c010a0
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata ffmpeg && adduser -D -u 10001 app
WORKDIR /app
ARG RELEASE_ID=local
LABEL org.opencontainers.image.revision=$RELEASE_ID
COPY --from=api /server ./server
COPY --from=web /web/out ./public
ENV ADDR=0.0.0.0:8080 STATIC_DIR=/app/public
USER app
EXPOSE 8080
CMD ["./server"]
