#!/bin/bash

# Script untuk development Go dengan Docker

function init_module() {
    echo "Initializing Go module..."
    docker run --rm -it \
        -v $(pwd):/app \
        -w /app \
        golang:1.25 \
        go mod init go-block-chain
}

function add_package() {
    if [ -z "$1" ]; then
        echo "Usage: $0 add <package_name>"
        echo "Example: $0 add github.com/gin-gonic/gin"
        exit 1
    fi
    
    echo "Adding package: $1"
    docker run --rm -it \
        -v $(pwd):/app \
        -w /app \
        golang:1.25 \
        go get $1
}

function tidy_module() {
    echo "Cleaning up dependencies..."
    docker run --rm -it \
        -v $(pwd):/app \
        -w /app \
        golang:1.25 \
        go mod tidy
}

function build_app() {
    echo "Building application..."
    docker run --rm -it \
        -v $(pwd):/app \
        -w /app \
        golang:1.25 \
        go build -o main .
}

function run_dev_server() {
    echo "Starting development server with live reload..."
    
    # Check if image exists, build only if needed
    if [[ "$(docker images -q go-block-chain 2> /dev/null)" == "" ]]; then
        echo "Image not found, building Docker image..."
        docker build -t go-block-chain .
    else
        echo "Using existing Docker image..."
    fi
    
    docker run --rm -it \
        -v $(pwd):/app \
        -w /app \
        -p 8080:8080 \
        go-block-chain
}

function rebuild_image() {
    echo "Rebuilding Docker image..."
    docker build -t go-block-chain .
}

# Main script logic
case "$1" in
    "init")
        init_module
        ;;
    "add")
        add_package "$2"
        ;;
    "tidy")
        tidy_module
        ;;
    "build")
        build_app
        ;;
    "dev")
        run_dev_server
        ;;
    "rebuild")
        rebuild_image
        ;;
    *)
        echo "Usage: $0 {init|add|tidy|build|dev|rebuild}"
        echo ""
        echo "Commands:"
        echo "  init          - Initialize Go module"
        echo "  add <package> - Add new package"
        echo "  tidy          - Clean up dependencies"
        echo "  build         - Build the application"
        echo "  dev           - Start development server with live reload"
        echo "  rebuild       - Rebuild Docker image"
        echo "  build         - Build the application"
        echo ""
        echo "Examples:"
        echo "  $0 init"
        echo "  $0 add github.com/gin-gonic/gin"
        echo "  $0 add github.com/gorilla/mux"
        echo "  $0 tidy"
        echo "  $0 build"
        exit 1
        ;;
esac