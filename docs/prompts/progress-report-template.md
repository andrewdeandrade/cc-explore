# Progress Report Generation Prompt Template

Use this prompt template to generate comprehensive, professional progress reports that capture both technical details and strategic insights.

## Standard Prompt Template

```
Generate a comprehensive development progress report for GridTelemetry covering [TIME_PERIOD/COMMIT_RANGE].

Analyze the commit range from [START_COMMIT] to [END_COMMIT] and create a detailed report that includes:

## Required Analysis Sections:

1. **Productivity Metrics**
   - Calculate exact line counts (additions, deletions, net)
   - Count commits and analyze development velocity
   - Compare productivity level and characterize the development period

2. **Technical Accomplishments** 
   - Categorize changes by: Infrastructure, Build System, Service Architecture, Testing, Documentation
   - Explain the significance of major changes, not just what changed
   - Identify architectural decisions and their strategic impact

3. **Code Quality Assessment**
   - Analyze the types of changes (features, fixes, refactoring, technical debt)
   - Assess build system health and test coverage
   - Note any major dependency updates or framework changes

4. **Strategic Context**
   - Explain how this period's work advances the project's overall goals
   - Identify problem-solving wins and technical challenges overcome
   - Connect individual changes to broader system capabilities

5. **Future Planning**
   - Identify technical debt introduced or resolved
   - Note areas that need follow-up work
   - Suggest next phase priorities based on current state

## Format Requirements:

- Professional tone suitable for stakeholders and team reviews
- Use specific examples from the codebase with file references
- Include commit hashes and clear tracking for continuity
- Organize with clear headings and bullet points for readability
- Conclude with actionable next steps and success metrics

## Git Commands to Run First:

```bash
# Get commit range statistics
git log --since="[TIME_PERIOD]" --numstat --pretty=format:"" | awk '{added+=$1; deleted+=$2} END {print "Added:", added, "Deleted:", deleted, "Net:", added-deleted}'

# Get commit list with messages
git log --since="[TIME_PERIOD]" --oneline

# Get detailed commit information
git log --since="[TIME_PERIOD]" --stat --pretty=fuller

# Identify start and end commits
git log --since="[TIME_PERIOD]" --oneline | tail -1  # Start commit
git log --since="[TIME_PERIOD]" --oneline | head -1  # End commit
```

Create a report that goes beyond basic git statistics to provide strategic insight into development progress and project advancement.
```

## Usage Examples

### Daily Report
```
Generate a comprehensive development progress report for GridTelemetry covering the last 24 hours.

Analyze the commit range from [YESTERDAY_COMMIT] to HEAD and create a detailed report...
[rest of template]
```

### Sprint Report  
```
Generate a comprehensive development progress report for GridTelemetry covering the current sprint (commits 531fe1a to HEAD).

Analyze the commit range from 531fe1a to HEAD and create a detailed report...
[rest of template]
```

### Custom Period
```
Generate a comprehensive development progress report for GridTelemetry covering August 10-12, 2025.

Analyze the commit range from [START] to [END] and create a detailed report...
[rest of template]
```

## Key Advantages of Prompt-Based Approach

1. **Rich Analysis**: Goes beyond git stats to provide strategic context and technical insights
2. **Professional Quality**: Suitable for stakeholders, team reviews, and project documentation
3. **Customizable**: Can adapt tone, focus areas, and detail level for different audiences
4. **Human Insight**: Captures the "why" and "significance" that automated tools miss
5. **Strategic Value**: Connects daily work to broader project goals and technical vision

## Quick Reference Commands

```bash
# Get basic stats for prompt input
git log --since="24 hours ago" --numstat --pretty=format:"" | awk '{added+=$1; deleted+=$2} END {print "Added:", added, "Deleted:", deleted, "Net:", added-deleted}'

# Get commit range
START_COMMIT=$(git log --since="24 hours ago" --oneline | tail -1 | cut -d' ' -f1)
END_COMMIT=$(git log --oneline -1 | cut -d' ' -f1)
echo "Commit range: $START_COMMIT to $END_COMMIT"

# Then use the prompt template with Claude to generate the comprehensive report
```