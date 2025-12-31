#!/bin/bash

PLATFORMS=( \
    "linux/386" \
    "linux/amd64" \
    "windows/amd64" \
    "darwin/amd64" \
)

EXECUTABLE_NAME="chatviewer"

WEB_DIR="web"

rm -rf *.zip dist
mkdir -p dist
rm -rf release
mkdir -p release

for PLATFORM_ARCH in "${PLATFORMS[@]}"
do
    IFS='/' read -ra PA <<< "$PLATFORM_ARCH"
    OS="${PA[0]}"
    ARCH="${PA[1]}"

    OUTPUT_BINARY="${EXECUTABLE_NAME}"
    if [[ "$OS" == "windows" ]]; then
        OUTPUT_BINARY="${OUTPUT_BINARY}.exe"
    fi

    echo "building ${OUTPUT_BINARY} ${PLATFORM_ARCH}..."
    env GOOS=$OS GOARCH=$ARCH go build -o "${OUTPUT_BINARY}" .

    WORK_DIR="dist/${EXECUTABLE_NAME}-${OS}-${ARCH}"
    mkdir -p "${WORK_DIR}"

    mv "${OUTPUT_BINARY}" "${WORK_DIR}/"
    cp -R "web" "${WORK_DIR}/"

    ZIP_FILE="${EXECUTABLE_NAME}-${OS}-${ARCH}.zip"
    cd dist && zip -qr "../release/${ZIP_FILE}" "${EXECUTABLE_NAME}-${OS}-${ARCH}" && cd ..

    rm -rf "${WORK_DIR}"
done

echo "All builds completed successfully!"

