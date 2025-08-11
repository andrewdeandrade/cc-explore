# Bazel Installation Guide

This project uses Bazel as the build system instead of Make. Follow the instructions below to install Bazel on your system.

## Installation

### macOS
```bash
# Using Homebrew
brew install bazel

# Or using Bazelisk (recommended for version management)
brew install bazelisk
```

### Ubuntu/Debian
```bash
# Add Bazel repository
curl -fsSL https://bazel.build/bazel-release.pub.gpg | gpg --dearmor >bazel-archive-keyring.gpg
sudo mv bazel-archive-keyring.gpg /usr/share/keyrings
echo "deb [arch=amd64 signed-by=/usr/share/keyrings/bazel-archive-keyring.gpg] https://storage.googleapis.com/bazel-apt stable jdk1.8" | sudo tee /etc/apt/sources.list.d/bazel.list

# Update and install
sudo apt update && sudo apt install bazel

# Or install Bazelisk
sudo wget -O /usr/local/bin/bazel https://github.com/bazelbuild/bazelisk/releases/latest/download/bazelisk-linux-amd64
sudo chmod +x /usr/local/bin/bazel
```

### Windows
```powershell
# Using Chocolatey
choco install bazel

# Or download from releases
# https://github.com/bazelbuild/bazel/releases
```

### Using Bazelisk (Cross-platform, recommended)
Bazelisk automatically downloads and runs the correct version of Bazel for your project:

```bash
# macOS/Linux
curl -fLo bazel https://github.com/bazelbuild/bazelisk/releases/latest/download/bazelisk-darwin-amd64
chmod +x bazel
sudo mv bazel /usr/local/bin/

# Windows
# Download bazelisk-windows-amd64.exe from GitHub releases
# Rename to bazel.exe and add to PATH
```

## Verification

After installation, verify Bazel is working:

```bash
bazel version
```

## Project Setup

1. **Initialize dependencies:**
   ```bash
   ./build.sh deps
   ```

2. **Generate BUILD files:**
   ```bash
   ./build.sh generate
   ```

3. **Build the project:**
   ```bash
   ./build.sh build
   ```

## Common Commands

The project includes a `build.sh` script that wraps common Bazel operations:

- `./build.sh help` - Show all available commands
- `./build.sh build` - Build the service
- `./build.sh test` - Run all tests
- `./build.sh lint` - Run linting
- `./build.sh clean` - Clean build artifacts
- `./build.sh docker-build` - Build Docker image
- `./build.sh validate` - Full project validation

## Direct Bazel Commands

You can also use Bazel directly:

```bash
# Build the service
bazel build //cmd/gridtelemetry-service:gridtelemetry-service

# Run tests
bazel test //...

# Build Docker image
bazel build //cmd/gridtelemetry-service:gridtelemetry-service-image

# Query targets
bazel query //...

# Clean
bazel clean
```

## Version Requirements

GridTelemetry requires **Bazel 6.0 or higher**. You can check your version:

```bash
bazel version
```

If you need to upgrade:

```bash
# macOS
brew upgrade bazel

# Ubuntu/Debian  
sudo apt update && sudo apt upgrade bazel

# Manual update - download new binary and replace existing
```

## Configuration

### Java Requirements

Bazel requires Java 11 or higher:

```bash
# Check Java version
java -version

# Install OpenJDK 11 if needed
# Ubuntu/Debian
sudo apt install -y openjdk-11-jdk

# macOS
brew install openjdk@11

# CentOS/RHEL/Fedora
sudo dnf install -y java-11-openjdk-devel
```

### Build Tools

Ensure you have required build tools:

```bash
# Ubuntu/Debian
sudo apt install -y build-essential

# CentOS/RHEL/Fedora  
sudo dnf groupinstall -y "Development Tools"

# macOS (install Xcode Command Line Tools)
xcode-select --install
```

## Troubleshooting

### Common Issues

**"command not found: bazel"**:
```bash
# Ensure Bazel is installed and in your PATH
# Try using Bazelisk instead of Bazel
```

**Java version issues**:
```bash
# Set JAVA_HOME if needed
export JAVA_HOME=/usr/lib/jvm/java-11-openjdk-amd64
echo 'export JAVA_HOME=/usr/lib/jvm/java-11-openjdk-amd64' >> ~/.bashrc
```

**Build failures**:
```bash
# Run full clean
bazel clean --expunge

# Check Go version matches WORKSPACE (1.21.0)
go version

# Update dependencies
./build.sh deps
```

**Build failures on macOS**:
```bash
# Install Xcode Command Line Tools
xcode-select --install

# Accept Xcode license
sudo xcodebuild -license accept
```

**Permission denied on build.sh**:
```bash
# Make the script executable
chmod +x build.sh
```

**Network issues**:
```bash
# Configure proxy if needed
bazel build --http_proxy=http://proxy.company.com:8080 //...
```

## IDE Integration

### VS Code
Install the Bazel extension:
- Extension ID: `BazelBuild.vscode-bazel`

### IntelliJ/GoLand  
Install the Bazel plugin:
- Go to Preferences → Plugins → Browse repositories
- Search for "Bazel" and install

## Performance Tips

1. **Use .bazelrc for configuration:**
   - The project includes optimized settings in `.bazelrc`

2. **Enable remote caching (optional):**
   ```bash
   # Add to .bazelrc
   build --remote_cache=grpc://your-cache-server:9092
   ```

3. **Parallel builds:**
   - Bazel automatically parallelizes builds
   - Adjust with `--jobs=N` if needed

## Migration from Make

The following Make commands have been replaced:

| Make Command | Bazel Equivalent |
|--------------|------------------|
| `make build` | `./build.sh build` |
| `make test` | `./build.sh test` |
| `make lint` | `./build.sh lint` |
| `make clean` | `./build.sh clean` |
| `make docker-build` | `./build.sh docker-build` |
| `make proto` | `./build.sh generate` |
| `make validate` | `./build.sh validate` |