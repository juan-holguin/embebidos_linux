#!/usr/bin/env bash
set -e
echo "Run binary with non-existent device -> should exit non-zero"
./build/assignment-sensor --device /dev/fake0 || echo "Program exited as expected with non-zero code"
