#!/bin/bash

# GridTelemetry Progress Report Generator
# Generates comprehensive daily development progress reports

set -euo pipefail

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Print status messages
print_status() {
    echo -e "${BLUE}[Progress Report]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PROGRESS_DIR="$REPO_ROOT/progress"

# Default values
DATE=""
SINCE_COMMIT=""
TIMEFRAME="24 hours ago"
OUTPUT_FILE=""
VERBOSE=false

# Help function
show_help() {
    cat << EOF
GridTelemetry Progress Report Generator

USAGE:
    ./scripts/generate-progress-report.sh [OPTIONS]

OPTIONS:
    -d, --date DATE         Date for the report (YYYY-MM-DD) [default: today]
    -s, --since COMMIT      Starting commit hash for comparison
    -t, --timeframe TIME    Time range for git log (default: "24 hours ago")
    -o, --output FILE       Output file path (default: progress/YYYY-MM-DD.md)
    -v, --verbose           Enable verbose output
    -h, --help             Show this help message

EXAMPLES:
    # Generate today's report
    ./scripts/generate-progress-report.sh

    # Generate report for specific date
    ./scripts/generate-progress-report.sh --date 2025-08-12

    # Generate report from specific commit
    ./scripts/generate-progress-report.sh --since 531fe1a

    # Generate report with custom timeframe
    ./scripts/generate-progress-report.sh --timeframe "48 hours ago"

    # Generate report with custom output file
    ./scripts/generate-progress-report.sh --output /path/to/custom-report.md
EOF
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -d|--date)
            DATE="$2"
            shift 2
            ;;
        -s|--since)
            SINCE_COMMIT="$2"
            shift 2
            ;;
        -t|--timeframe)
            TIMEFRAME="$2"
            shift 2
            ;;
        -o|--output)
            OUTPUT_FILE="$2"
            shift 2
            ;;
        -v|--verbose)
            VERBOSE=true
            shift
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            print_error "Unknown option: $1"
            show_help
            exit 1
            ;;
    esac
done

# Set defaults
if [[ -z "$DATE" ]]; then
    DATE=$(date +%Y-%m-%d)
fi

if [[ -z "$OUTPUT_FILE" ]]; then
    OUTPUT_FILE="$PROGRESS_DIR/$DATE.md"
fi

# Ensure progress directory exists
mkdir -p "$PROGRESS_DIR"

print_status "Generating progress report for $DATE"

# Change to repository root
cd "$REPO_ROOT"

# Determine commit range
if [[ -n "$SINCE_COMMIT" ]]; then
    COMMIT_RANGE="${SINCE_COMMIT}..HEAD"
    START_COMMIT="$SINCE_COMMIT"
    print_status "Using commit range: $COMMIT_RANGE"
else
    print_status "Using timeframe: $TIMEFRAME"
    # Get commits from the specified timeframe
    if git log --since="$TIMEFRAME" --oneline | head -1 > /dev/null 2>&1; then
        START_COMMIT=$(git log --since="$TIMEFRAME" --oneline | tail -1 | cut -d' ' -f1)
        END_COMMIT=$(git log --since="$TIMEFRAME" --oneline | head -1 | cut -d' ' -f1)
        COMMIT_RANGE="${START_COMMIT}..${END_COMMIT}"
        if [[ "$START_COMMIT" == "$END_COMMIT" ]]; then
            COMMIT_RANGE="$END_COMMIT"
        fi
    else
        print_warning "No commits found in timeframe '$TIMEFRAME', using last 24 hours"
        START_COMMIT=$(git log --since="24 hours ago" --oneline | tail -1 | cut -d' ' -f1)
        END_COMMIT=$(git log --since="24 hours ago" --oneline | head -1 | cut -d' ' -f1)
        COMMIT_RANGE="${START_COMMIT}..${END_COMMIT}"
    fi
fi

# Get the ending commit (HEAD or latest in range)
END_COMMIT=$(git log --oneline -1 | cut -d' ' -f1)

# Calculate statistics
if [[ -n "$SINCE_COMMIT" ]]; then
    STATS=$(git log --numstat --pretty=format:"" "$COMMIT_RANGE" | awk '{added+=$1; deleted+=$2} END {print added" "deleted" "(added-deleted)}')
    COMMIT_COUNT=$(git log --oneline "$COMMIT_RANGE" | wc -l | xargs)
else
    STATS=$(git log --since="$TIMEFRAME" --numstat --pretty=format:"" | awk '{added+=$1; deleted+=$2} END {print added" "deleted" "(added-deleted)}')
    COMMIT_COUNT=$(git log --since="$TIMEFRAME" --oneline | wc -l | xargs)
fi

# Parse statistics
ADDED=$(echo $STATS | cut -d' ' -f1)
DELETED=$(echo $STATS | cut -d' ' -f2)
NET=$(echo $STATS | cut -d' ' -f3)

# Handle empty stats
if [[ -z "$ADDED" || "$ADDED" == "0" ]]; then
    ADDED="0"
fi
if [[ -z "$DELETED" || "$DELETED" == "0" ]]; then
    DELETED="0"
fi
if [[ -z "$NET" || "$NET" == "0" ]]; then
    NET="0"
fi

# Get commit messages
if [[ -n "$SINCE_COMMIT" ]]; then
    COMMITS=$(git log --oneline "$COMMIT_RANGE" | head -10)
else
    COMMITS=$(git log --since="$TIMEFRAME" --oneline | head -10)
fi

# Get start commit description
START_COMMIT_DESC=$(git log --oneline -1 "$START_COMMIT" 2>/dev/null | cut -d' ' -f2- || echo "Unknown commit")
END_COMMIT_DESC=$(git log --oneline -1 "$END_COMMIT" 2>/dev/null | cut -d' ' -f2- || echo "Unknown commit")

if [[ "$VERBOSE" == "true" ]]; then
    print_status "Statistics calculated:"
    echo "  Added: $ADDED lines"
    echo "  Deleted: $DELETED lines" 
    echo "  Net: $NET lines"
    echo "  Commits: $COMMIT_COUNT"
    echo "  Start: $START_COMMIT ($START_COMMIT_DESC)"
    echo "  End: $END_COMMIT ($END_COMMIT_DESC)"
fi

# Generate the report
print_status "Generating report: $OUTPUT_FILE"

cat > "$OUTPUT_FILE" << EOF
# GridTelemetry Development Progress - $(date -d "$DATE" +"%B %d, %Y" 2>/dev/null || date +"%B %d, %Y")

## 🚀 Development Sprint Summary

$(if [[ "$COMMIT_COUNT" -gt 0 ]]; then
    if [[ "$NET" -gt 10000 ]]; then
        echo "An incredibly productive development period that significantly advanced GridTelemetry's capabilities."
    elif [[ "$NET" -gt 5000 ]]; then
        echo "A highly productive development period with substantial progress across multiple areas."
    elif [[ "$NET" -gt 1000 ]]; then
        echo "A productive development period with meaningful progress on key features."
    elif [[ "$NET" -gt 100 ]]; then
        echo "A focused development period with targeted improvements and fixes."
    else
        echo "A maintenance and cleanup period with important refinements."
    fi
else
    echo "No development activity during this period."
fi)

### 📌 **Commit Range**
- **Starting Commit:** \`$START_COMMIT\` - $START_COMMIT_DESC
- **Ending Commit:** \`$END_COMMIT\` - $END_COMMIT_DESC
- **Total Commits:** $COMMIT_COUNT commits

### 📊 **Productivity Metrics**

**Code Statistics:**
- **Total Additions:** **$(printf "%'d" "$ADDED") lines**
- **Total Deletions:** **$(printf "%'d" "$DELETED") lines**  
- **Net Lines Added:** **$(if [[ "$NET" -ge 0 ]]; then echo "+"; fi)$(printf "%'d" "$NET") lines**

$(if [[ "$COMMIT_COUNT" -gt 0 ]]; then
echo "**Development Velocity:**"
echo "- **Average per commit:** $(( NET / COMMIT_COUNT )) net lines"
echo "- **Commit frequency:** $COMMIT_COUNT commits in reporting period"
fi)

---

## 📝 **Commits Summary**

$(if [[ -n "$COMMITS" ]]; then
    echo "$COMMITS" | while IFS= read -r commit; do
        echo "- \`$(echo "$commit" | cut -d' ' -f1)\` - $(echo "$commit" | cut -d' ' -f2-)"
    done
else
    echo "No commits found in the specified time range."
fi)

---

## 📊 **Detailed File Changes**

$(if [[ "$COMMIT_COUNT" -gt 0 ]]; then
    echo "\`\`\`"
    if [[ -n "$SINCE_COMMIT" ]]; then
        git log --stat --oneline "$COMMIT_RANGE" | head -50
    else
        git log --since="$TIMEFRAME" --stat --oneline | head -50
    fi
    echo "\`\`\`"
else
    echo "No file changes to report."
fi)

---

## 🔄 **Current Status**

### **Build Status**
$(
# Check if build script exists and run a quick status check
if [[ -f "$REPO_ROOT/build.sh" ]]; then
    echo "- Build system: Available (\`./build.sh\`)"
    if ./build.sh quick-check >/dev/null 2>&1; then
        echo "- Quick check: ✅ Passing"
    else
        echo "- Quick check: ❌ Issues detected"
    fi
else
    echo "- Build system: Not configured"
fi
)

### **Repository Health**
- **Working directory:** $(if git diff --quiet && git diff --staged --quiet; then echo "✅ Clean"; else echo "⚠️  Has uncommitted changes"; fi)
- **Branch:** \`$(git branch --show-current)\`
- **Last commit:** $(git log -1 --pretty=format:"%cr")

---

## 🔗 **For Next Report**

To continue tracking productivity from where this period ended:

\`\`\`bash
# Calculate next period's changes from this commit
./scripts/generate-progress-report.sh --since $END_COMMIT

# Or generate report for specific date range
./scripts/generate-progress-report.sh --date $(date -d "$DATE + 1 day" +%Y-%m-%d 2>/dev/null || date -v+1d +%Y-%m-%d 2>/dev/null || echo "YYYY-MM-DD")
\`\`\`

**Starting Point for Next Summary:** \`$END_COMMIT\` ($END_COMMIT_DESC)

---

*Generated on: $(date)*  
*Repository: GridTelemetry*  
*Commit Range: $START_COMMIT..$END_COMMIT*  
*Report Generator: scripts/generate-progress-report.sh*
EOF

print_success "Progress report generated: $OUTPUT_FILE"

# Show summary
print_status "Report Summary:"
echo "  📅 Date: $DATE"
echo "  📊 Net Lines: $(if [[ "$NET" -ge 0 ]]; then echo "+"; fi)$(printf "%'d" "$NET")"
echo "  📝 Commits: $COMMIT_COUNT"
echo "  📄 File: $OUTPUT_FILE"

# Optionally open the file
if command -v code >/dev/null 2>&1; then
    print_status "Opening report in VS Code..."
    code "$OUTPUT_FILE"
elif [[ "$VERBOSE" == "true" ]]; then
    print_status "Report preview:"
    head -20 "$OUTPUT_FILE"
fi
EOF