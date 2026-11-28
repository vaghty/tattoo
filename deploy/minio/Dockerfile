# Registry fallback for the same pinned PGSTY Silo release on Linux AMD64.
ARG REGISTRY_PREFIX=
FROM ${REGISTRY_PREFIX}alpine:3.23@sha256:85fe1e81d6758c208f3e1eed4338a1997e19d4be002d4dd32d3100c9a8c010a0 AS verify
WORKDIR /archives
COPY server.tar.gz client.tar.gz ./
RUN printf '%s\n' \
    '378adce81515d31d48d8ac9b79effc62980e964c470fb06cc3ee8984786c2f4d  server.tar.gz' \
    '68875c7fdd06a76af12b74753506df65226d1bec65a405d2617d76448c229ba2  client.tar.gz' \
    | sha256sum -c - && mkdir server client && \
    tar -xzf server.tar.gz -C server silo LICENSE NOTICE && \
    tar -xzf client.tar.gz -C client mcli LICENSE NOTICE CREDITS

FROM ${REGISTRY_PREFIX}alpine:3.23@sha256:85fe1e81d6758c208f3e1eed4338a1997e19d4be002d4dd32d3100c9a8c010a0
LABEL org.opencontainers.image.source="https://github.com/pgsty/silo" \
      org.opencontainers.image.revision="44e848fedf8cec3d8c0da4b1aa8422390a2b7a8b"
COPY --from=verify /archives/server/silo /usr/local/bin/silo
COPY --from=verify /archives/client/mcli /usr/local/bin/mcli
COPY --from=verify /archives/server/LICENSE /archives/server/NOTICE /licenses/silo/
COPY --from=verify /archives/client/LICENSE /archives/client/NOTICE /archives/client/CREDITS /licenses/mcli/
RUN mkdir /data && chown 10001:10001 /data
USER 10001:10001
ENV HOME=/tmp
ENTRYPOINT ["silo"]
