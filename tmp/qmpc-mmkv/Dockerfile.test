FROM debian:trixie-slim AS toolchain
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       gcc libc6-dev meson ninja-build ca-certificates patch git-core gcovr \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src

FROM toolchain AS test
COPY . .
RUN meson setup build -Dwerror=true -Ddefault_library=static -Db_coverage=true \
    && meson compile -C build \
    && meson test -C build --print-errorlogs \
    && ninja -C build coverage \
    && mkdir -p /out \
    && cp -r \
         build/meson-logs/testlog.txt \
         build/meson-logs/testlog.json \
         build/meson-logs/testlog.junit.xml \
         build/meson-logs/coverage.txt \
         build/meson-logs/coverage.xml \
         build/meson-logs/coveragereport \
         /out/

FROM scratch AS reports
COPY --from=test /out/ /
