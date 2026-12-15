# --- Étape 1 : compilation ---
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /quelpoke .

# --- Étape 2 : image finale minimale ---
FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
ENV VERSION=${VERSION} \
    ADDR=0.0.0.0 \
    PORT=8080
COPY --from=build /quelpoke /quelpoke
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/quelpoke"]
