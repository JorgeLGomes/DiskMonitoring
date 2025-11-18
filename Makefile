# --- Project Configuration ---
PROJECT_NAME := DiskMonitoring
AUTHOR := Jorge Gomes

# Directory setup
SRC_DIR := src
BIN_DIR := bin

# Define all other local directories here (e.g., scripts, daemon, config)
LOCAL_DIRS := $(BIN_DIR) $(CRONTAB_DIR) # <-- UPDATED: Includes crontab directory

# Define Log Directories
LOCAL_LOG_DIR := log
SYSTEM_LOG_DIR := /var/log/$(PROJECT_NAME)

# Installation path for executables
INSTALL_BIN_DIR := /usr/local/bin

# Default to local setup if LOG_LOCATION is not specified
ifeq ($(LOG_LOCATION), system)
	LOG_TARGET := setup_system_log
	CURRENT_LOG_DIR := $(SYSTEM_LOG_DIR)
else
	# THIS IS THE DEFAULT PATH WHEN LOG_LOCATION IS NOT SET
	LOG_TARGET := setup_local_log
	CURRENT_LOG_DIR := $(LOCAL_LOG_DIR)
endif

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

.PHONY: all clean setup configure install uninstall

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
	mkdir -p $@

# Create log directory (requires sudo when installing)
setup: $(LOCAL_DIRS) $(LOG_TARGET)
	@echo "Setup complete. Log directory location: $(CURRENT_LOG_DIR)."

# Target 1: Creates the local 'log' directory (no sudo required)
setup_local_log:
	@echo "Creating local log directory: $(LOCAL_LOG_DIR)"
	mkdir -p $(LOCAL_LOG_DIR)

# Target 2: Creates the system-wide log directory (requires sudo)
setup_system_log:
	@echo "Creating system log directory: $(SYSTEM_LOG_DIR) (requires sudo)"
	@if [ ! -d "$(SYSTEM_LOG_DIR)" ]; then \
		sudo mkdir -p $(SYSTEM_LOG_DIR); \
		sudo chown -R $(USER):$(USER) $(SYSTEM_LOG_DIR); \
		echo "Created and set ownership for $(SYSTEM_LOG_DIR)"; \
	fi

## --- Installation Targets ---

# Installs compiled executables to /usr/local/bin and EXPLICITLY sets up the system log directory.
install: $(ALL_TARGETS) setup_system_log
	@echo "Installing binaries to $(INSTALL_BIN_DIR) (requires sudo)"
	# Copy binaries to /usr/local/bin
	sudo install -m 755 $(CXX_TARGET) $(INSTALL_BIN_DIR)
	sudo install -m 755 $(GO_TARGET) $(INSTALL_BIN_DIR)
	@echo "Installation complete. Executables are available system-wide."

# A target to clean up the installed files
uninstall:
	@echo "Removing installed executables from $(INSTALL_BIN_DIR) (requires sudo)"
	sudo rm -f $(INSTALL_BIN_DIR)/$(notdir $(CXX_TARGET)) # Removes disk_check
	sudo rm -f $(INSTALL_BIN_DIR)/$(notdir $(GO_TARGET))  # Removes logcheck
	@echo "Uninstall complete."

# Clean compiled binaries and temporary files
clean:
	rm -f $(ALL_TARGETS)
	@echo "Cleaned compiled binaries from $(BIN_DIR)."

