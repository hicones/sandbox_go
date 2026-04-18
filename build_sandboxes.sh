#!/bin/bash

echo "Building Go Sandbox..."
docker build -t sandbox-go -f deploy/sandbox/go.dockerfile .

echo "Building Python Sandbox..."
docker build -t sandbox-python -f deploy/sandbox/python.dockerfile .

echo "Building Node.js Sandbox..."
docker build -t sandbox-node -f deploy/sandbox/node.dockerfile .

echo "All sandbox images built successfully!"
