FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/reconstruction-service ./services/reconstruction-service/cmd/reconstruction-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/reconstruction-service /reconstruction-service
EXPOSE 8085
ENTRYPOINT ["/reconstruction-service"]

