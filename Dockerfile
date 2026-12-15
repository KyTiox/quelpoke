FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /quelpoke .

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
ENV VERSION=$VERSION
COPY --from=build /quelpoke /quelpoke
ENTRYPOINT ["/quelpoke"]
