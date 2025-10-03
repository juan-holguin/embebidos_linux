#!/usr/bin/env bash
set -e
echo "Enable and start service..."
sudo systemctl enable --now assignment-sensor.service
echo "Waiting 3 intervals..."
sleep 16
echo "Service status:"
sudo systemctl status assignment-sensor.service --no-pager
echo "Tail log (try /tmp then /var/tmp):"
if [ -f /tmp/assignment_sensor.log ]; then
  tail -n 10 /tmp/assignment_sensor.log
else
  tail -n 10 /var/tmp/assignment_sensor.log
fi
echo "Stopping service..."
sudo systemctl stop assignment-sensor.service
