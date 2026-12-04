# Official Go 1.26.11 Bookworm image, pinned to its published manifest digest.
FROM golang:1.26.11-bookworm@sha256:ea47ee45f1284d60f9cc09cb2c3bb4f508c256b640bd8bb30342ff13d1adcb52

ARG APT_MIRROR
RUN if [ -n "$APT_MIRROR" ]; then sed -i "s|http://deb.debian.org|$APT_MIRROR|g" /etc/apt/sources.list.d/debian.sources; fi \
    && apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl git make gcc libc6-dev pkg-config python3 xz-utils \
    && rm -rf /var/lib/apt/lists/*

ARG TARGETARCH
ARG NODE_DOWNLOAD_BASE=https://nodejs.org/dist
# These hashes are from Node's official v22.21.1 SHASUMS256.txt.
RUN case "$TARGETARCH" in \
      amd64) node_arch=x64; node_sha=680d3f30b24a7ff24b98db5e96f294c0070f8f9078df658da1bce1b9c9873c88 ;; \
      arm64) node_arch=arm64; node_sha=e660365729b434af422bcd2e8e14228637ecf24a1de2cd7c916ad48f2a0521e1 ;; \
      *) echo "Unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac \
    && curl --fail --location --max-time 180 "$NODE_DOWNLOAD_BASE/v22.21.1/node-v22.21.1-linux-$node_arch.tar.xz" -o /tmp/node.tar.xz \
    && echo "$node_sha  /tmp/node.tar.xz" | sha256sum --check - \
    && tar -xJf /tmp/node.tar.xz -C /usr/local --strip-components=1 \
    && rm /tmp/node.tar.xz

ARG NPM_REGISTRY=https://registry.npmjs.org
RUN npm install --global pnpm@10.8.0 --registry="$NPM_REGISTRY" --fetch-retries=3 --fetch-timeout=60000 \
    && pnpm --version


WORKDIR /workspace
ENV CGO_ENABLED=1
CMD ["sleep", "infinity"]
