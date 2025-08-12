#!/bin/bash

# GridTelemetry Progress Report Prompt Preparation
# Gathers git data and generates a prompt for Claude to create comprehensive reports

set -euo pipefail

# Color codes for output
BLUE='\033[0;34m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Print status messages
print_status() {
    echo -e "${BLUE}[Progress Prep]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Default values
TIMEFRAME="24 hours ago"
SINCE_COMMIT=""
OUTPUT_FILE=""

# Help function
show_help() {
    cat << EOF
GridTelemetry Progress Report Prompt Preparation

USAGE:
    ./scripts/prepare-progress-prompt.sh [OPTIONS]

OPTIONS:
    -s, --since COMMIT      Starting commit hash for comparison
    -t, --timeframe TIME    Time range for git log (default: "24 hours ago")
    -o, --output FILE       Save prompt to file instead of displaying
    -h, --help             Show this help message

EXAMPLES:
    # Prepare prompt for last 24 hours
    ./scripts/prepare-progress-prompt.sh

    # Prepare prompt from specific commit
    ./scripts/prepare-progress-prompt.sh --since 531fe1a

    # Prepare prompt for last week
    ./scripts/prepare-progress-prompt.sh --timeframe "1 week ago"

    # Save prompt to file
    ./scripts/prepare-progress-prompt.sh --output prompt.txt
EOF
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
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
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            show_help
            exit 1
            ;;
    esac
done

# Change to repository root
cd "$REPO_ROOT"

print_status "Gathering git data for progress report..."

# Determine commit range and gather statistics
if [[ -n "$SINCE_COMMIT" ]]; then
    COMMIT_RANGE="${SINCE_COMMIT}..HEAD"
    START_COMMIT="$SINCE_COMMIT"
    STATS=$(git log --numstat --pretty=format:"" "$COMMIT_RANGE" | awk '{added+=$1; deleted+=$2} END {print added" "deleted" "(added-deleted)}')
    COMMIT_COUNT=$(git log --oneline "$COMMIT_RANGE" | wc -l | xargs)
    COMMITS=$(git log --oneline "$COMMIT_RANGE")
    TIME_DESC="from commit $SINCE_COMMIT to HEAD"
else
    START_COMMIT=$(git log --since="$TIMEFRAME" --oneline | tail -1 | cut -d' ' -f1 2>/dev/null || echo "")
    STATS=$(git log --since="$TIMEFRAME" --numstat --pretty=format:"" | awk '{added+=$1; deleted+=$2} END {print added" "deleted" "(added-deleted)}')
    COMMIT_COUNT=$(git log --since="$TIMEFRAME" --oneline | wc -l | xargs)
    COMMITS=$(git log --since="$TIMEFRAME" --oneline)
    TIME_DESC="for the last $TIMEFRAME"
fi

# Get end commit
END_COMMIT=$(git log --oneline -1 | cut -d' ' -f1)

# Parse statistics
ADDED=$(echo $STATS | cut -d' ' -f1)
DELETED=$(echo $STATS | cut -d' ' -f2)  
NET=$(echo $STATS | cut -d' ' -f3)

# Handle empty stats
if [[ -z "$ADDED" || "$ADDED" == "0" ]]; then ADDED="0"; fi
if [[ -z "$DELETED" || "$DELETED" == "0" ]]; then DELETED="0"; fi
if [[ -z "$NET" || "$NET" == "0" ]]; then NET="0"; fi
if [[ -z "$START_COMMIT" ]]; then START_COMMIT="N/A"; fi

# Get current date for report
CURRENT_DATE=$(date +%Y-%m-%d)

# Generate the prompt
PROMPT_CONTENT="# GridTelemetry Progress Report Request

Generate a comprehensive development progress report for GridTelemetry covering **$TIME_DESC**.

## Git Statistics Summary
- **Commit Range:** \`$START_COMMIT\` to \`$END_COMMIT\`
- **Total Commits:** $COMMIT_COUNT commits
- **Lines Added:** $ADDED
- **Lines Deleted:** $DELETED  
- **Net Lines:** $NET
- **Report Date:** $CURRENT_DATE

## Recent Commits
\`\`\`
$COMMITS
\`\`\`

## Analysis Request

Please analyze this commit range and create a detailed report that includes:

### 1. **Productivity Metrics**
- Break down the $NET net lines and $COMMIT_COUNT commits
- Characterize the development velocity and productivity level
- Compare this period to typical development patterns

### 2. **Technical Accomplishments** 
- Categorize changes by: Infrastructure, Build System, Service Architecture, Testing, Documentation
- Explain the **significance** of major changes, not just what changed
- Identify architectural decisions and their strategic impact
- Reference specific files and code changes where relevant

### 3. **Code Quality & System Health**
- Analyze the types of changes (features, fixes, refactoring, technical debt)
- Assess overall project health and build system status
- Note any major dependency updates or framework improvements

### 4. **Strategic Context & Problem Solving**
- Explain how this period's work advances GridTelemetry's overall goals
- Identify major technical challenges that were overcome
- Connect individual commits to broader system capabilities and business value

### 5. **Future Planning & Next Steps**
- Identify any technical debt introduced or resolved
- Note areas requiring follow-up work or known issues
- Suggest next phase priorities based on current project state
- Provide clear continuation point for next report

## Format Requirements

- **Professional tone** suitable for stakeholders, team reviews, and project documentation
- **Specific examples** from the codebase with file references and line numbers where helpful
- **Clear commit hash tracking** for perfect continuity with future reports
- **Well-organized sections** with clear headings and bullet points for readability
- **Actionable insights** rather than just descriptive summaries
- **Success metrics** and concrete accomplishments highlighted

## Output Location

Please format this as a complete markdown document ready to save as:
\`progress/$CURRENT_DATE.md\`

The report should capture both the technical depth and strategic significance of this development period, going well beyond basic git statistics to provide genuine insight into project advancement and technical decision-making.

---

*Prompt prepared by: scripts/prepare-progress-prompt.sh*  
*Generated on: $(date)*"

# Output the prompt
if [[ -n "$OUTPUT_FILE" ]]; then
    echo "$PROMPT_CONTENT" > "$OUTPUT_FILE"
    print_success "Progress report prompt saved to: $OUTPUT_FILE"
    print_status "Next step: Use this prompt with Claude to generate the comprehensive report"
else
    echo ""
    echo "=================================================================================="
    echo "PROGRESS REPORT PROMPT - Copy this to Claude:"
    echo "=================================================================================="
    echo ""
    echo "$PROMPT_CONTENT"
    echo ""
    echo "=================================================================================="
    echo ""
    print_success "Prompt ready! Copy the above text to Claude for comprehensive report generation."
fi

print_status "Summary:"
echo "  📅 Period: $TIME_DESC"
echo "  📊 Net Lines: $NET ($ADDED added, $DELETED deleted)"
echo "  📝 Commits: $COMMIT_COUNT"
echo "  🔗 Range: $START_COMMIT..$END_COMMIT"