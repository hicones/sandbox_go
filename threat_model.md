# Threat Model: Secure Code Execution Sandbox

This document outlines the security threats considered during the design and implementation of the sandbox and how they are mitigated.

## 1. Resource Exhaustion (DoS)

### Infinite Loops
- **Threat**: User code runs forever, consuming a CPU core and worker slot.
- **Mitigation**: Strict timeouts (10s) enforced by both the Docker engine and the Go `context`.

### Fork Bombs
- **Threat**: User code creates thousands of processes to crash the host or container engine.
- **Mitigation**: `PidsLimit: 20` restricts the maximum number of simultaneous processes within a container.

### Memory Exhaustion (OOM)
- **Threat**: User code allocates all available host memory.
- **Mitigation**: `Memory: 128MB` hard limit. The container is killed by the OOM killer if it exceeds this threshold.

## 2. Escape and Lateral Movement

### Container Escape
- **Threat**: Malicious code exploits kernel vulnerabilities to break out of the container.
- **Mitigation**: 
  - `SecurityOpt: ["no-new-privileges:true"]` prevents escalation.
  - `User: 1000` (non-root) limits the impact of a breach.
  - `CapDrop: ["ALL"]` removes all Linux capabilities.
  - **Kernel Isolation**: Configurable support for **gVisor** (`runsc`). By setting `DOCKER_RUNTIME=runsc`, the sandbox uses a user-space kernel to intercept syscalls, providing superior protection against container escape exploits.

### Network Access
- **Threat**: Code tries to access other internal services or connect to the internet (e.g., botnets, data exfiltration).
- **Mitigation**: `NetworkMode: none`. All network interfaces (except loopback) are disabled.

### Filesystem Tampering
- **Threat**: Code tries to modify the sandbox environment or read sensitive host files.
- **Mitigation**: `ReadonlyRootfs: true`. The container filesystem is immutable. Small temp areas are provided via isolated mounts if needed.

## 3. Data Integrity and Privacy

### Result Poisoning
- **Threat**: Code tries to overwrite job results or falsify logs.
- **Mitigation**: Logs are captured via standard Docker `stdout/stderr` streams which are managed by the privileged Worker, not the container itself.

### Cross-Job Interference
- **Threat**: One job reads data from another job.
- **Mitigation**: Each job runs in a unique, ephemeral container that is automatically removed (`AutoRemove: true`) after completion.

## 4. Limitations and Future Improvements

- **Kernel Vulnerabilities**: Mitigated via optional **gVisor** support. For maximum security, ensure `runsc` is installed and the `DOCKER_RUNTIME` environment variable is set.
- **Cold Starts**: Each job runs in a fresh container. While this adds ~100-200ms of latency, it is a deliberate security choice to ensure **Perfect Forward Secrecy** of execution environments. Reusing containers would risk data leakage through side-channels or left-over filesystem state.
- **Disk I/O Limits**: Mitigated via `BlkioWeight: 100` in the Docker host configuration, ensuring sandbox jobs cannot saturate the host's I/O bandwidth.
