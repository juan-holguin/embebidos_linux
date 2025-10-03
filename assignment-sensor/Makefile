BINARY=assignment-sensor
BUILD_DIR=build
PREFIX=/usr/local
SYSTEMD_UNIT=systemd/assignment-sensor.service

.PHONY: all build clean install uninstall

all: build

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./src

clean:
	rm -rf $(BUILD_DIR)

install: build
	@echo "Installing binary to $(PREFIX)/bin and unit to /etc/systemd/system (requires sudo)"
	sudo install -m 0755 $(BUILD_DIR)/$(BINARY) $(PREFIX)/bin/$(BINARY)
	sudo cp $(SYSTEMD_UNIT) /etc/systemd/system/
	sudo systemctl daemon-reload

enable:
	sudo systemctl enable --now assignment-sensor.service

disable:
	sudo systemctl disable --now assignment-sensor.service

uninstall:
	@echo "Removing service and binary (requires sudo)"
	sudo systemctl disable --now assignment-sensor.service || true
	sudo rm -f /etc/systemd/system/assignment-sensor.service
	sudo rm -f $(PREFIX)/bin/$(BINARY)
	sudo systemctl daemon-reload

test:
	@./tests/happy_path.sh
	@./tests/failure_path.sh
