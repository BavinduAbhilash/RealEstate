FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/analytics-service ./services/analytics-service/cmd/analytics-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/analytics-service /analytics-service
EXPOSE 8094
ENTRYPOINT ["/analytics-service"]

