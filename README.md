# stellar-agent-gate

Sybil-protected AI agent bounty settlement and \x402\ payment gate built on Stellar Testnet for **Stellar Hacks: Full Orbit (2026)**.

## What It Does
- **Zero-Bloat Sybil Gating:** Enforces one-agent-one-claim via deterministic SHA-256 scoped nullifiers before releasing escrow funds.
- **On-Chain Stellar Settlement:** Constructs, signs, and submits native Stellar Testnet payment transactions with nullifier audit memos (\x402:<hash>\).
- **Automated Testnet Provisioning:** Generates ephemeral sponsor/agent keypairs and funds them via Stellar Friendbot out of the box.

## How to Run
Requires **Go 1.22+** and internet access to Stellar Testnet Horizon & Friendbot:

\\\ash
git clone https://github.com
cd stellar-agent-gate
go mod tidy
go run ./cmd/stellar-gate
\\\

## Live Stellar Testnet Verification
Run \go run ./cmd/stellar-gate\ to generate live Testnet transaction hashes verifiable on [Stellar Expert Testnet](https://stellar.expert):
- **Sample Tx Hash:** _(Paste your generated Testnet Tx Hash here after first run)_
- **Optional Soroban Contract ID:** _(Deploy via GitHub Codespaces if adding on-chain nullifier storage)_