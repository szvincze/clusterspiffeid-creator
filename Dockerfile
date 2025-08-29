FROM golang:1.24.5-alpine AS go
ENV PATH=${PATH}:/go/bin
ENV GO111MODULE=on
ENV CGO_ENABLED=0
ENV GOBIN=/bin

FROM go AS build
WORKDIR /build
COPY go.mod go.sum ./
COPY . .
RUN go build -o /bin/clusterspiffeid-creator .

FROM alpine AS runtime
COPY --from=build /bin/clusterspiffeid-creator /bin/clusterspiffeid-creator
ENTRYPOINT [ "/bin/clusterspiffeid-creator" ]
