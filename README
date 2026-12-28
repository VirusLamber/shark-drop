<div align="center">

<img src="assets/banner.png" alt="Shark-Drop Banner" width="720" />

# 🦈 shark-drop

**Zero-dependency HTTP file bridge & rapid dev bootstrapper for RezzOS-Workbench and minimal Linux environments.**

[![Release](https://shields.io)](https://github.com)
[![Go Version](https://shields.io)](https://go.dev)
[![Platform](https://shields.io)](#)
[![License](https://shields.io)](#)

</div>

---

## ⚡ Why shark-drop?

Minimal virtual environments like **RezzOS-Workbench** are built for speed, which means no heavy runtimes, no Samba shares, and no bloated GUI tools out of the box. **shark-drop** compiles into a single static binary and solves two daily headaches in seconds:

* **Instant Host ↔ VM File Transfer:** Spins up a dark-mode local web server in your current directory so you can drag-and-drop files from your host browser without configuring shared folders.
* **One-Command Dev Environments:** Automatically pulls the required toolchain via `apk` and generates a clean starter file so you can start coding immediately.

---

## 🚀 Quick Install

Install the latest pre-built static binary directly to `/usr/local/bin`:

```sh
curl -fsSL https://githubusercontent.com | sh
```

> **Embedding into RezzOS-Workbench:** Add the one-liner above to your image build script to ship `shark-drop` pre-installed out of the box.

---

## 🛠️ Commands

| Command | Description | Example |
| :--- | :--- | :--- |
| `shark-drop serve [port]` | Starts the local web file bridge in the current directory (default port: `8080`). | `shark-drop serve 9000` |
| `shark-drop init <stack>` | Installs toolchain packages via `apk` and creates a starter template (`c`, `py`, `go`). | `shark-drop init c` |

---

## 🖥️ QEMU Port Forwarding Setup

To access the web bridge from your host machine's browser (`http://localhost:8080`), make sure port `8080` is forwarded in your QEMU launch flags:

```sh
-netdev user,id=net0,hostfwd=tcp::8080-:8080 -device virtio-net-pci,netdev=net0
```

Once the VM is running, execute `shark-drop serve` inside your target folder and open `http://localhost:8080` on your host.

---

<div align="center">
  <sub>Built with 🦈 for minimal Linux workflows.</sub>
</div>
