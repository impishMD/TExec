# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM node:26-alpine3.25 AS frontend
WORKDIR /src/web
COPY web/package*.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY web/ ./
COPY util/appearance/themes.json /src/util/appearance/themes.json
COPY api-docs.yml /src/api-docs.yml
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=frontend /src/api/public ./api/public
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags netgo \
    -ldflags "-s -w -X github.com/impishMD/TExec/util.Ver=$VERSION -X github.com/impishMD/TExec/util.Commit=$COMMIT -X github.com/impishMD/TExec/util.Date=$BUILD_DATE" \
    -o /out/texec ./cli

FROM --platform=$BUILDPLATFORM alpine:3.25 AS tools
RUN apk add --no-cache curl unzip
ARG TARGETARCH
# renovate: datasource=github-releases depName=opentofu/opentofu
ENV OPENTOFU_VERSION=1.13.11
# renovate: datasource=github-releases depName=hashicorp/terraform
ENV TERRAFORM_VERSION=1.17.3
# renovate: datasource=github-releases depName=gruntwork-io/terragrunt
ENV TERRAGRUNT_VERSION=1.2.4

COPY deployment/docker/tool-checksums.txt /checksums
WORKDIR /downloads
RUN set -eu; \
    tofu="tofu_${OPENTOFU_VERSION}_linux_${TARGETARCH}.tar.gz"; \
    terraform="terraform_${TERRAFORM_VERSION}_linux_${TARGETARCH}.zip"; \
    terragrunt="terragrunt_linux_${TARGETARCH}"; \
    curl -fsSL --retry 3 -O "https://github.com/opentofu/opentofu/releases/download/v${OPENTOFU_VERSION}/$tofu"; \
    curl -fsSL --retry 3 -O "https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/$terraform"; \
    curl -fsSL --retry 3 -O "https://github.com/gruntwork-io/terragrunt/releases/download/v${TERRAGRUNT_VERSION}/$terragrunt"; \
    for file in "$tofu" "$terraform" "$terragrunt"; do \
        grep -F "  $file" /checksums > /tmp/verify && sha256sum -c /tmp/verify || exit 1; \
    done; \
    tar -xzf "$tofu" -C /tmp tofu; \
    unzip "$terraform" terraform -d /tmp; \
    mv "$terragrunt" /tmp/terragrunt; \
    chmod +x /tmp/terragrunt

FROM alpine:3.25 AS runtime

ARG TARGETARCH="amd64"
# renovate: datasource=pypi depName=ansible
ARG ANSIBLE_VERSION=15.1.0
ENV ANSIBLE_VERSION=${ANSIBLE_VERSION}
ARG ANSIBLE_VENV_PATH=/opt/texec/apps/ansible/${ANSIBLE_VERSION}/venv

RUN apk add --no-cache -U \
    bash curl git gnupg mysql-client openssh-client-default python3 py3-pip rsync sshpass tar tini tzdata unzip wget zip jq && \
    rm -rf /var/cache/apk/* && \
    adduser -D -u 1001 -G root texec && \
    mkdir -p /tmp/texec && \
    mkdir -p /etc/texec && \
    mkdir -p /var/lib/texec && \
    mkdir -p /opt/texec && \
    chown -R texec:0 /tmp/texec && \
    chown -R texec:0 /etc/texec && \
    chown -R texec:0 /var/lib/texec && \
    chown -R texec:0 /opt/texec && \
    find /usr/lib/python* -iname __pycache__ | xargs rm -rf

RUN echo $'Host *\n  StrictHostKeyChecking no\n  UserKnownHostsFile /dev/null' > /etc/ssh/ssh_config.d/texec.conf

WORKDIR /home/texec

RUN apk add --no-cache -U python3-dev build-base openssl-dev libffi-dev cargo && \
     mkdir -p ${ANSIBLE_VENV_PATH} && \
     python3 -m venv ${ANSIBLE_VENV_PATH} --system-site-packages && \
     source ${ANSIBLE_VENV_PATH}/bin/activate && \
     pip3 install --no-cache-dir --upgrade pip ansible==${ANSIBLE_VERSION} boto3 botocore requests pywinrm passlib paramiko && \
     apk del python3-dev build-base openssl-dev libffi-dev cargo && \
     rm -rf /var/cache/apk/* && \
     find ${ANSIBLE_VENV_PATH} -iname __pycache__ | xargs rm -rf && \
     chown -R texec:0 /opt/texec

COPY --chown=1001:0 ./deployment/docker/server/ansible.cfg /etc/ansible/ansible.cfg
COPY --chown=1001:0 --chmod=755 deployment/docker/server/server-wrapper /usr/local/bin/
COPY --from=builder --chown=1001:0 --chmod=755 /out/texec /usr/local/bin/
COPY --from=tools /tmp/tofu /usr/local/bin/
COPY --from=tools /tmp/terraform /usr/local/bin/
COPY --from=tools /tmp/terragrunt /usr/local/bin/

USER 1001
EXPOSE 3000

ENV VIRTUAL_ENV="$ANSIBLE_VENV_PATH"
ENV PATH="$ANSIBLE_VENV_PATH/bin:$PATH"

# Preventing ansible zombie processes. Tini kills zombies.
ENTRYPOINT ["/sbin/tini", "--"]

LABEL org.opencontainers.image.title="TExec" \
      org.opencontainers.image.description="TExec — task automation for Ansible, Terraform, OpenTofu and scripts" \
      org.opencontainers.image.source="https://github.com/impishMD/TExec" \
      org.opencontainers.image.licenses="MIT"
COPY LICENSE NOTICE THIRD-PARTY-LICENSES.md /usr/share/licenses/texec/
COPY --chown=1001:0 --chmod=755 deployment/docker/runner/runner-wrapper /usr/local/bin/

FROM runtime AS job
CMD ["/usr/local/bin/texec", "task-worker"]

FROM runtime AS runner
CMD ["/usr/local/bin/runner-wrapper"]

FROM runtime AS server
CMD ["/usr/local/bin/server-wrapper"]
