FROM golang@sha256:4fa7c968ba93f1635670522dbb01a2c78150443e1385746924566079f36570ea AS runtime
FROM mcr.microsoft.com/playwright@sha256:6e51ecafc37cbc4a35e851b5610767561f89e7f0de7d2e91032b74a24f854199
COPY --from=runtime /usr/bin/python3.11 /usr/local/bin/python3
COPY --from=runtime /usr/lib/python3.11 /usr/local/lib/python3.11
COPY node_modules/playwright /tools/playwright
COPY node_modules/playwright-core /tools/playwright-core
ENV NODE_PATH=/tools PYTHONDONTWRITEBYTECODE=1
RUN python3 -c "import csv, hashlib, json, zipfile, struct, unittest, zlib" && node -e "require('node:fs').accessSync(require('playwright').chromium.executablePath()); if (require('playwright/package.json').version !== '1.66.1') process.exit(1)"
USER 65532:65532
