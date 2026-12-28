# AGENTS.md — Autonomous Agent Integration Guide

## Overview
``stellar-agent-gate`` provides deterministic SHA-256 nullifier gating and atomic Stellar Testnet settlement for autonomous AI agents (x402 / micro-task bounties).

## One-Command Execution
```bash
go run ./cmd/stellar-gate
```

## Verification Contract
1. Each agent derives a scoped nullifier: ``SHA256("stellar-x402-gate|" + scopeID + "|" + agentSecret)``.
2. ``SettleVerifiedClaim`` verifies the nullifier has not been consumed and attaches the first 16 hex chars as a Stellar ``MemoText`` (``x402:<nullifier_prefix>``) on-chain.
3. Duplicate claims using the same nullifier are rejected before transaction construction.
