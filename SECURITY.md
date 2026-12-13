# Security Policy

## Supported Versions

| Version | Supported |
|---|---|
| `1.x` (v3 Work Order / `truth.json` v2.0) | Yes |

## Reporting a Vulnerability

Please report suspected security vulnerabilities in **G1 Estate Factory** to **`security@g1163rt.ai`**. Do not open public GitHub issues for undisclosed vulnerabilities.

## Security Design Guarantees

- **Local-only synthetic generation:** Every generated estate binds strictly to `127.0.0.1:<port>` (`--base-port 18000` default) with zero remote targets and zero real credentials.
- **Explicit synthetic labeling:** All weak/broken cryptographic configurations, certificates, SBOMs, and CMDB claims are generated locally and labeled `SYNTHETIC` in `ESTATE.md`, `truth.json`, `declared.json`, `software/*.sbom.json`, and header comments of every config file.
- **No key bytes in `truth.json`:** Ground-truth manifests record key properties (algorithm, size, validity dates), never private key bytes.
- **No truth leakage in local discovery:** `~/.g1/estates/<estate-id>.json` stores metadata and filesystem paths only — never embedded ground-truth assertions.
- **Clean teardown:** `estate-factory down` removes all live containers, networks, volumes, and the local discovery descriptor.
