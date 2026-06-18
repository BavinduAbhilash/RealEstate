FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/lead-service ./services/lead-service/cmd/lead-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/lead-service /lead-service
EXPOSE 8089
ENTRYPOINT ["/lead-service"]

