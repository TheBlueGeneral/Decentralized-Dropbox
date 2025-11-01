Decentralized Personal Dropbox (CRDT Sync Mesh)
----------------------------------------------------

This is a demo, fully-contained project that implements a privacy-first P2P file sync prototype
using WebRTC datachannels, Automerge CRDT for metadata, AES-256-GCM encryption for content,
and a minimal Go signaling + static file server.

What it provides (demo-level):
- Browser-based client (open multiple tabs or devices on the same LAN) that forms a P2P mesh.
- CRDT (Automerge) for file metadata (file list, chunk references) => conflict-free merges.
- Chunking + SHA-256 content-addressed deduplication and AES-256-GCM encryption of chunks.
- Signaling server in Go (no Redis required; presence stored in memory). Server also serves static files.

Limitations & Notes:
- This is a demo prototype. For production you would add:
  - Persistent presence (Redis), authentication, access control.
  - Robust NAT traversal (TURN servers), better error handling, chunk retransmission strategies.
  - Large-file streaming optimizations and resumable uploads.
- The passphrase/key is stored in localStorage in this demo for convenience; in production use an external key management method.
- The server uses gorilla/websocket (go modules will fetch it on first build).

Run (requirements: Go 1.18+):
1. cd server
2. go run main.go
3. Open http://localhost:8080 in two browser tabs or different devices on the same LAN.
4. The UI will auto-generate a workspace key (stored in localStorage). You can replace it.
5. Add files in one tab; the other tab should receive the Automerge snapshot and request missing chunks from peers.
6. Download files from peers when chunks are available.

Files in this project:
- server/main.go            : Go signaling and static server
- server/go.mod             : Go modules
- web/index.html            : Browser client (Automerge + simple-peer via CDN)
- README.md                 : This file

ZIP contents are ready. Enjoy the demo!

