FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/user-service ./services/user-service/cmd/user-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/user-service /user-service
EXPOSE 8081
ENTRYPOINT ["/user-service"]

