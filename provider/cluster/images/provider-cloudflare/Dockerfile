# The provider runs the Cloudflare Terraform provider in-process (no-fork):
# no terraform CLI and no provider binary are shipped in the image.
FROM alpine:3.24.4
LABEL org.opencontainers.image.source="https://github.com/samr037/crossplane-cloudflare-demo" \
      org.opencontainers.image.description="Crossplane provider for Cloudflare" \
      org.opencontainers.image.licenses="Apache-2.0"
RUN apk --no-cache add ca-certificates

ARG TARGETOS
ARG TARGETARCH
ARG TERRAFORM_VERSION
ARG TERRAFORM_PROVIDER_SOURCE
ARG TERRAFORM_PROVIDER_VERSION

ADD "bin/${TARGETOS}_${TARGETARCH}/provider" /usr/local/bin/provider

# Read by the provider at start-up (flag defaults); informational in no-fork mode.
ENV TERRAFORM_VERSION=${TERRAFORM_VERSION}
ENV TERRAFORM_PROVIDER_SOURCE=${TERRAFORM_PROVIDER_SOURCE}
ENV TERRAFORM_PROVIDER_VERSION=${TERRAFORM_PROVIDER_VERSION}

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["provider"]
