#!/usr/bin/env bash
# Prints a new ES256 signing key: EC P-256, PKCS#8 PEM. Works with LibreSSL and OpenSSL 3.
set -euo pipefail
# The named curve matters: Go rejects keys that spell out the curve parameters.
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -pkeyopt ec_param_enc:named_curve
