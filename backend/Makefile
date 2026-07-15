# Makefile for building the Go backend project to an executable (exe)

# Config
APP_NAME = backend.exe
MAIN_FILE = main.go

# Default target when simply running 'make'
.PHONY: all
all: build

# Build target: Compiles the Go code into an executable
.PHONY: build
build:
	@echo "Building $(APP_NAME)..."
	go build -o $(APP_NAME) $(MAIN_FILE)
	@echo "Build complete! You can run it with .\$(APP_NAME)"

# Run target: Builds the project first, then runs the executable
.PHONY: run
run: build
	@echo "Starting $(APP_NAME)..."
	.\$(APP_NAME)

# Clean target: Removes the compiled executable and cleans go cache
.PHONY: clean
clean:
	@echo "Cleaning up..."
	go clean
	-del $(APP_NAME) 2>NUL || rm -f $(APP_NAME)
