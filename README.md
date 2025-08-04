# Preface
This project was generated with Claud 4 Sonnet. 
The purpose was to explore the Golang programming language. 
For transparency, we have included the prompt and response of the LLM.

## Prompt
Define a project that allows a linux host to be controlled with a set of API. Write the code for this project and document the available endpoints.

## Response

I'll help you create a project for controlling a Linux host through a set of APIs. Let me plan this project first, then I'll generate the necessary code and documentation.

I'll create a RESTful API server in Go that allows for various system operations on a Linux host, including:
1. System information retrieval
2. Process management
3. File operations
4. User management
5. Network configuration

Let me generate the code for this project now.I'll create a Linux host control API project with Go. Let me create the necessary files for this project:
* Update go.mod with required dependencies
* Create configuration handler
* Implement system information handlers
* Implement filesystem handlers
* Implement service management handlers
* Create README documentation
* Create Makefile for common operations


# Linux Host Control API

A RESTful API service that allows remote control and monitoring of a Linux host system. This project provides a comprehensive set of endpoints for system monitoring, process management, file system operations, command execution, and service management.

## Features

- **System Information**: Get CPU, memory, disk, and network statistics
- **Process Management**: List, monitor, and control system processes
- **File System Operations**: List, read, write, and delete files and directories
- **Command Execution**: Execute shell commands remotely with timeout control
- **Service Management**: Control system services (start, stop, restart)

## Installation

### Prerequisites

- Go 1.24 or later
- Linux operating system (Ubuntu, Debian, CentOS, etc.)

### Building from Source

```bash
# Clone the repository
git clone https://github.com/yourusername/linux-host-api.git
cd linux-host-api

# Install dependencies
go mod download

# Build the application
go build -o linux-host-api
```

### Running the Service

```bash
# Run with default settings (listening on port 8080)
./linux-host-api

# Run with custom settings
LISTEN_ADDR=:8000 DEBUG=true ./linux-host-api
```

## Configuration

The application can be configured using the following environment variables:

- `LISTEN_ADDR`: Server listening address (default: `:8080`)
- `DEBUG`: Enable debug mode (default: `false`)

## API Endpoints

### System Information

- `GET /api/v1/system/info` - Get general system information
- `GET /api/v1/system/cpu` - Get CPU information and usage
- `GET /api/v1/system/memory` - Get memory information and usage
- `GET /api/v1/system/disk` - Get disk partitions and usage information
- `GET /api/v1/system/network` - Get network interfaces and usage statistics

### Process Management

- `GET /api/v1/process/list` - List all running processes
- `GET /api/v1/process/:pid` - Get detailed information about a specific process
- `DELETE /api/v1/process/:pid` - Terminate a process

### File System Operations

- `GET /api/v1/fs/list/*path` - List files and directories in the specified path
- `GET /api/v1/fs/read/*path` - Read the contents of a file
- `POST /api/v1/fs/write/*path` - Write content to a file
- `DELETE /api/v1/fs/*path` - Delete a file or directory
- `POST /api/v1/fs/mkdir/*path` - Create a directory

### Command Execution

- `POST /api/v1/command/exec` - Execute a shell command

### Service Management

- `GET /api/v1/service/list` - List all system services
- `GET /api/v1/service/:service` - Get status information for a specific service
- `POST /api/v1/service/:service/start` - Start a system service
- `POST /api/v1/service/:service/stop` - Stop a system service
- `POST /api/v1/service/:service/restart` - Restart a system service

## Documentation

For complete API documentation, see the `/docs` endpoint of the running service.

## Security Considerations

This API provides powerful control over the host system. For production use, consider implementing:

- API authentication and authorization
- TLS/SSL encryption
- Rate limiting
- Access control for sensitive operations

## Examples

### Get System Information

```bash
curl -X GET http://localhost:8080/api/v1/system/info
```

### List Running Processes

```bash
curl -X GET http://localhost:8080/api/v1/process/list
```

### Execute a Command

```bash
curl -X POST http://localhost:8080/api/v1/command/exec \
  -H "Content-Type: application/json" \
  -d '{"command":"ls","args":["-la","/var"],"timeout":10}'
```

### Read a File

```bash
curl -X GET http://localhost:8080/api/v1/fs/read/etc/hosts
```

### Write to a File

```bash
curl -X POST http://localhost:8080/api/v1/fs/write/tmp/test.txt \
  -H "Content-Type: application/json" \
  -d '{"content":"Hello world","mode":644}'
```

### Restart a Service

```bash
curl -X POST http://localhost:8080/api/v1/service/nginx/restart
```

## License

MIT
