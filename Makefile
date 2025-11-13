# --- Project Configuration ---
PROJECT_NAME := DiskMonitoring
AUTHOR := Jorge Gomes

# Directory setup
SRC_DIR := src
BIN_DIR := bin
#LOG_DIR := /var/log/$(PROJECT_NAME)
LOG_DIR := log/DiskMonitoring

# C++ Configuration
CXX := g++
CXXFLAGS := -std=c++17 -Wall -O2
CXX_SOURCE := $(SRC_DIR)/log/disk_check.cpp
CXX_TARGET := $(BIN_DIR)/disk_check

# Go Configuration
GO_SOURCE := $(SRC_DIR)/logcheck/logcheck.go
GO_TARGET := $(BIN_DIR)/logcheck

# All targets
ALL_TARGETS := $(CXX_TARGET) $(GO_TARGET)

.PHONY: all clean setup

# Default target: compile everything
all: setup $(ALL_TARGETS)

## --- Build Targets ---

# Build the C++ executable
$(CXX_TARGET): $(CXX_SOURCE) | $(BIN_DIR)
	$(CXX) $(CXXFLAGS) -o $@ $<

# Build the Go executable
$(GO_TARGET): $(GO_SOURCE) | $(BIN_DIR)
	go build -o $@ $<

## --- Utility Targets ---

# Create necessary directories
$(BIN_DIR):
	mkdir -p $(BIN_DIR)

# Create log directory (requires sudo when installing)
setup: $(BIN_DIR)
	@echo "Checking/creating log directory: $(LOG_DIR)"
	@if [ ! -d "$(LOG_DIR)" ]; then \
	    sudo mkdir -p $(LOG_DIR); \
	    sudo chown -R $(USER):$(USER) $(LOG_DIR); \
	fi
	@echo "Setup complete. Binaries will be placed in $(BIN_DIR)."

# Clean compiled binaries and temporary files
clean:
	rm -f $(ALL_TARGETS)
	@echo "Cleaned compiled binaries from $(BIN_DIR)."
