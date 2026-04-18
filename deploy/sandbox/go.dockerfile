FROM golang:1.26-alpine
RUN adduser -D -u 1000 sandbox
USER sandbox
WORKDIR /home/sandbox
# Go needs a file to run, so we will mount/write main.go
CMD ["go", "run", "main.go"]
