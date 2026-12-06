ARG REGISTRY_PREFIX=
FROM ${REGISTRY_PREFIX}node:24.22.0-alpine@sha256:44fce696f38ba8c987c4db89954051000bbd05ffd8d8659ba15ed4a8602e937f AS build
WORKDIR /admin
RUN apk upgrade --no-cache && corepack enable
COPY admin/package.json admin/yarn.lock admin/.yarnrc.yml ./
RUN yarn install --immutable
COPY admin/ ./
COPY web/lib/appearance.ts web/lib/browser-appearance.ts web/lib/browser-request.ts /web/lib/
ENV NEXT_TELEMETRY_DISABLED=1
RUN yarn test && yarn lint && yarn build && yarn typecheck

FROM ${REGISTRY_PREFIX}nginx:1.29-alpine@sha256:5616878291a2eed594aee8db4dade5878cf7edcb475e59193904b198d9b830de
RUN apk upgrade --no-cache
ARG RELEASE_ID=local
LABEL org.opencontainers.image.revision=$RELEASE_ID
COPY admin/deploy/nginx.conf /etc/nginx/nginx.conf
COPY --from=build /admin/.build/headers.conf /etc/nginx/admin-headers.conf
COPY --from=build /admin/.build/csp-map.conf /etc/nginx/admin-csp-map.conf
COPY --from=build /admin/out /usr/share/nginx/html
USER nginx
RUN nginx -t
EXPOSE 8080
ENTRYPOINT ["nginx", "-g", "daemon off;"]
