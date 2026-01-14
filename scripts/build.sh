#!/usr/bin/env bash

set -euo pipefail
IFS=$'\n\t'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly SCRIPT_DIR
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
readonly PROJECT_ROOT
readonly BINARY_NAME="gh-status"
readonly DIST_DIR="${PROJECT_ROOT}/dist"

# Build info
VERSION="${VERSION:-dev}"
COMMIT="${COMMIT:-$(git -C "$PROJECT_ROOT" rev-parse --short HEAD 2>/dev/null || echo 'unknown')}"
DATE="${DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"

# Platforms to build
PLATFORMS=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
)

log_info() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] INFO: $*"
}

log_error() {
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] ERROR: $*" >&2
}

cleanup() {
    log_info "Build complete"
}

trap cleanup EXIT

build_single() {
    local goos="$1"
    local goarch="$2"
    local output="${DIST_DIR}/${BINARY_NAME}-${goos}-${goarch}"

    log_info "Building for ${goos}/${goarch}..."

    GOOS="$goos" GOARCH="$goarch" go build \
        -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}" \
        -o "$output" \
        "${PROJECT_ROOT}/cmd/gh-status"

    log_info "  -> ${output}"
}

build_current() {
    local output="${PROJECT_ROOT}/${BINARY_NAME}"

    log_info "Building for current platform..."

    go build \
        -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}" \
        -o "$output" \
        "${PROJECT_ROOT}/cmd/gh-status"

    log_info "  -> ${output}"
}

build_all() {
    log_info "Building ${BINARY_NAME} v${VERSION}"
    log_info "Commit: ${COMMIT}"
    log_info "Date: ${DATE}"

    # Create dist directory
    mkdir -p "$DIST_DIR"

    # Build for all platforms
    for platform in "${PLATFORMS[@]}"; do
        IFS='/' read -r goos goarch <<< "$platform"
        build_single "$goos" "$goarch"
    done

    log_info "All binaries built successfully!"
    log_info "Output directory: ${DIST_DIR}"
    ls -lh "$DIST_DIR"
}

show_help() {
    cat << EOF
Usage: $(basename "$0") [OPTIONS]

Build gh-status for various platforms.

Options:
    --all                 Build for all platforms (linux/darwin, amd64/arm64)
    --current             Build only for the current platform (default)
    --os <os>             Target OS: linux, darwin
    --arch <arch>         Target architecture: amd64, arm64
    --clean               Remove dist directory before building
    --skip-tests          Skip running tests before building
    -h, --help            Show this help message

Environment Variables:
    VERSION     Version string (default: dev)
    COMMIT      Git commit hash (default: auto-detected)
    DATE        Build date (default: current time)

Examples:
    ./build.sh                           # Build for current platform
    ./build.sh --all                     # Build for all platforms
    ./build.sh --os linux --arch amd64   # Build for Linux x86_64
    ./build.sh --os darwin --arch arm64  # Build for macOS Apple Silicon
    ./build.sh --clean --all             # Clean and build all
    ./build.sh --skip-tests              # Build without running tests
EOF
}

main() {
    cd "$PROJECT_ROOT"

    local build_all_platforms=false
    local clean=false
    local skip_tests=false
    local target_os=""
    local target_arch=""

    while [[ $# -gt 0 ]]; do
        case $1 in
            --all)
                build_all_platforms=true
                shift
                ;;
            --current)
                build_all_platforms=false
                shift
                ;;
            --os)
                target_os="$2"
                shift 2
                ;;
            --arch)
                target_arch="$2"
                shift 2
                ;;
            --clean)
                clean=true
                shift
                ;;
            --skip-tests)
                skip_tests=true
                shift
                ;;
            -h|--help)
                show_help
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                show_help
                exit 1
                ;;
        esac
    done

    # Validate OS/arch if specified
    if [[ -n "$target_os" || -n "$target_arch" ]]; then
        if [[ -z "$target_os" || -z "$target_arch" ]]; then
            log_error "Both --os and --arch must be specified together"
            exit 1
        fi
        if [[ ! "$target_os" =~ ^(linux|darwin)$ ]]; then
            log_error "Invalid OS: $target_os (must be: linux, darwin)"
            exit 1
        fi
        if [[ ! "$target_arch" =~ ^(amd64|arm64)$ ]]; then
            log_error "Invalid arch: $target_arch (must be: amd64, arm64)"
            exit 1
        fi
    fi

    # Clean if requested
    if [[ "$clean" == "true" ]]; then
        log_info "Cleaning dist directory..."
        rm -rf "$DIST_DIR"
    fi

    # Ensure dependencies
    log_info "Downloading dependencies..."
    go mod tidy

    # Run vet and tests (unless skipped)
    if [[ "$skip_tests" == "false" ]]; then
        log_info "Running go vet..."
        go vet ./... || {
            log_error "go vet found issues! Fix them before building."
            exit 1
        }

        log_info "Running tests..."
        go test ./... || {
            log_error "Tests failed! Fix tests before building."
            exit 1
        }
    else
        log_info "Skipping vet and tests..."
    fi

    # Build
    if [[ -n "$target_os" && -n "$target_arch" ]]; then
        # Specific platform build
        mkdir -p "$DIST_DIR"
        log_info "Building ${BINARY_NAME} v${VERSION}"
        build_single "$target_os" "$target_arch"
    elif [[ "$build_all_platforms" == "true" ]]; then
        build_all
    else
        build_current
    fi
}

main "$@"
