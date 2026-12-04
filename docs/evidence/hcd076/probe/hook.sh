#!/bin/sh
cat > /tmp/hcd076-probe/hook-payload.json
printf '{"continue":false,"stopReason":"HCD076_REDUCED_SYNTHETIC"}'
