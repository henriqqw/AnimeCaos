FROM ubuntu@sha256:68ee22004a9109b44973313b02ff7b1de250f1de0f5ecb628d73f579aaff33ac

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
    autoconf=2.71-3 \
    automake=1:1.16.5-1.3ubuntu1 \
    build-essential=12.10ubuntu1 \
    ca-certificates=20260816ubuntu0.24.04.1 \
    gperf=3.1-1build1 \
    git=1:2.43.0-1ubuntu7.4 \
    libexpat1-dev=2.6.1-2ubuntu0.6 \
    libffi-dev=3.4.6-1build1 \
    libtool=2.4.7-7build1 \
    nasm=2.16.01-1build1 \
    ninja-build=1.11.1-2 \
    openjdk-21-jdk-headless=21.0.12.1+1-1~24.04.4 \
    pkg-config=1.8.1-2build1 \
    python3=3.12.3-0ubuntu2.1 \
    unzip=6.0-28ubuntu4.1 \
    wget=1.21.4-1ubuntu4.5 \
    zlib1g-dev=1:1.3.dfsg-3.1ubuntu2.3 \
    && rm -rf /var/lib/apt/lists/*

COPY scripts/meson /usr/local/bin/meson
RUN chmod 0755 /usr/local/bin/meson \
    && mkdir -p /opt/meson \
    && wget --https-only --tries=2 \
      'https://files.pythonhosted.org/packages/08/84/1ae2022a3562ac011c80c090e387a07e189d077b01fe58a266759b8fc2ff/meson-1.11.0-py3-none-any.whl' \
      -O /tmp/meson-1.11.0-py3-none-any.whl \
    && echo '9774eb62bbf2cb8043aa3feb771c09b510d112c0c382221e29aea7453ecce753  /tmp/meson-1.11.0-py3-none-any.whl' | sha256sum --check --status \
    && unzip -q /tmp/meson-1.11.0-py3-none-any.whl -d /opt/meson \
    && rm /tmp/meson-1.11.0-py3-none-any.whl \
    && meson --version | grep -Fx '1.11.0'

ENV PYTHONPATH=/opt/meson

WORKDIR /work
ENTRYPOINT ["/bin/bash"]
