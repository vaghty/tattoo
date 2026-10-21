FROM node:24.22.0-alpine@sha256:44fce696f38ba8c987c4db89954051000bbd05ffd8d8659ba15ed4a8602e937f AS build
WORKDIR /admin
RUN corepack enable
COPY package.json yarn.lock .yarnrc.yml ./
RUN yarn install --immutable
COPY . ./
ENV NEXT_TELEMETRY_DISABLED=1
RUN yarn test && yarn lint && yarn build && yarn typecheck

FROM nginx:1.29-alpine@sha256:5616878291a2eed594aee8db4dade5878cf7edcb475e59193904b198d9b830de
COPY deploy/nginx.conf /etc/nginx/nginx.conf
COPY --from=build /admin/.build/headers.conf /etc/nginx/admin-headers.conf
COPY --from=build /admin/out /usr/share/nginx/html
USER nginx
EXPOSE 8080
ENTRYPOINT ["nginx", "-g", "daemon off;"]
