#!/bin/bash

# Build script for make-csr-cli
# Creates binaries for multiple platforms

VERSION=$(grep 'version = ' src/cmd/root.go | sed 's/.*version = "\(.*\)"/\1/')
BUILD_DIR="dist"
BINARY_NAME="make-csr"

echo "Building make-csr-cli v${VERSION}"
echo "=============================="

# Clean previous builds
rm -rf ${BUILD_DIR}
mkdir -p ${BUILD_DIR}

# Build for each platform
platforms=(
    "darwin/amd64"
    "darwin/arm64"
    "linux/amd64"
    "linux/arm64"
    "windows/amd64"
)

for platform in "${platforms[@]}"; do
    IFS='/' read -r -a platform_split <<< "$platform"
    GOOS=${platform_split[0]}
    GOARCH=${platform_split[1]}
    
    output_name="${BINARY_NAME}-${GOOS}-${GOARCH}"
    
    if [ $GOOS = "windows" ]; then
        output_name="${output_name}.exe"
    fi
    
    echo "Building for ${GOOS}/${GOARCH}..."
    
    env GOOS=${GOOS} GOARCH=${GOARCH} go build \
        -ldflags="-s -w" \
        -o "${BUILD_DIR}/${output_name}" \
        src/main.go
    
    if [ $? -ne 0 ]; then
        echo "Failed to build for ${GOOS}/${GOARCH}"
        exit 1
    fi
    
    # Compress the binary
    if command -v upx &> /dev/null; then
        echo "Compressing ${output_name}..."
        upx --best --lzma "${BUILD_DIR}/${output_name}" > /dev/null 2>&1
    fi
    
    echo "✓ Built ${output_name}"
done

# Create tar.gz archives for each platform
echo ""
echo "Creating archives..."
cd ${BUILD_DIR}

for file in make-csr-*; do
    if [[ "$file" == *.exe ]]; then
        # For Windows, create a zip file
        zip -q "${file%.exe}.zip" "$file"
        echo "✓ Created ${file%.exe}.zip"
    else
        # For Unix systems, create tar.gz
        tar -czf "${file}.tar.gz" "$file"
        echo "✓ Created ${file}.tar.gz"
    fi
done

cd ..

echo ""
echo "Build complete! Binaries are in ${BUILD_DIR}/"
ls -lh ${BUILD_DIR}/