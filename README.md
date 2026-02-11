# Go Services Collection

A modular Go project containing multiple services and shared components organized in a single repository.

This repository follows a multi-service layout, where each folder represents an independent application or scheduled job while sharing common utilities and configurations.

---

## 📦 Project Structure

- **common/** – Shared utilities, helpers, and reusable components
- **config/** – Configuration management and environment setup
- **cron/** – Scheduled jobs and background workers
- **eatsapp/** – Service module (application-specific logic)
- **helloworld/** – Example / starter service
- **tools/** – Internal development tools and scripts
- **.standby/** – Reserved or experimental components

Root-level files:

- `go.mod` / `go.sum` – Go module definition
- `Makefile` – Build and task automation
- `.gitignore` – Git exclusions
- `.arcconfig` – Arcanist configuration
- `METADATA` – Project metadata

---

## 🚀 Getting Started

### Prerequisites

- Go 1.20+ (recommended)
- Make (optional, for using Makefile commands)

---

## 🔧 Setup

Clone the repository:

```bash
git clone <repository-url>
cd <repository-name>
