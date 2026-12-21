#!/bin/sh
./radix-cluster-cleanup "${COMMAND}" \
  --log-level=${LOG_LEVEL:-info} \
  --period=${PERIOD} \
  --cleanup-start=${CLEANUP_START} \
  --cleanup-end=${CLEANUP_END} \
  --cleanup-days=${CLEANUP_DAYS} \
  --inactive-days-before-stop=${INACTIVE_DAYS_BEFORE_STOP:-7} \
  --inactive-days-before-deletion=${INACTIVE_DAYS_BEFORE_DELETION:-28} >/dev/null