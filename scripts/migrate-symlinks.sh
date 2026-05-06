#!/usr/bin/env bash
# migrate-symlinks.sh — Create wrapper scripts for old Floyd binary names
# that route through the unified `floyd --profile` system.
#
# Usage: sudo ./migrate-symlinks.sh [--install-dir /usr/local/bin]
#
# After running, old commands like `floyd-10x run "prompt"` will work by
# routing through `floyd --profile 10x run "prompt"`.

set -euo pipefail

INSTALL_DIR="${1:-/usr/local/bin}"
FLOYD_BIN="${INSTALL_DIR}/floyd"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Profile name → former binary name mapping
declare -A PROFILES=(
    [default]="floyd-ff-real"
    [10x]="floyd-10x"
    [creative]="floyd-creative"
    [forensic]="floyd-forensic"
    [stability]="floyd-stability"
    [surgical]="floyd-surgical"
    [superfloyd]="superfloyd-real"
    [test]="fork-real"
)

echo "=== Floyd Harness Symlink Migration ==="
echo "Install dir: ${INSTALL_DIR}"
echo "Unified binary: ${FLOYD_BIN}"
echo ""

# Check unified binary exists
if ! command -v floyd &>/dev/null; then
    echo "ERROR: 'floyd' command not found. Install the unified binary first."
    exit 1
fi

echo "Found floyd at: $(command -v floyd)"
echo ""

# Create wrapper scripts
created=0
skipped=0

for profile in "${!PROFILES[@]}"; do
    binary_name="${PROFILES[$profile]}"
    wrapper_path="${INSTALL_DIR}/${binary_name}"

    if [[ -f "${wrapper_path}" && ! -L "${wrapper_path}" ]]; then
        echo "SKIP: ${wrapper_path} exists as a regular file (not overwriting)"
        skipped=$((skipped + 1))
        continue
    fi

    # Remove old symlink if it exists
    if [[ -L "${wrapper_path}" ]]; then
        rm -f "${wrapper_path}"
    fi

    # Create wrapper script
    cat > "${wrapper_path}" <<WRAPPER
#!/usr/bin/env bash
# ${binary_name} wrapper — routes through unified floyd binary with profile '${profile}'
exec floyd --profile ${profile} "\$@"
WRAPPER

    chmod +x "${wrapper_path}"
    echo "CREATED: ${wrapper_path} → floyd --profile ${profile}"
    created=$((created + 1))
done

echo ""
echo "=== Summary ==="
echo "Created: ${created}"
echo "Skipped: ${skipped}"
echo ""
echo "Test with: floyd-10x profile show 10x"
